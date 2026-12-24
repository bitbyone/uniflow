package knowledge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// checkEvery is how often the repositories are looked at for changes.
const checkEvery = 5 * time.Minute

// readTimeout bounds reading one repository.
const readTimeout = 5 * time.Minute

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher
	repos Repositories
	log   *slog.Logger
	now   func() time.Time
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher, repos Repositories, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{store: store, tx: tx, pub: pub, repos: repos, log: log, now: time.Now}
}

// commit runs fn in a transaction, and says that something changed.
func (s *Service) commit(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveKnowledgeUpdated})
		return fn(ctx)
	})
}

// Registry is all there is, without the files.
type Registry struct {
	Sources     []Source     `json:"sources"`
	Items       []Item       `json:"items"`
	Assignments []Assignment `json:"assignments"`
}

func (s *Service) Registry(ctx context.Context) (Registry, error) {
	var r Registry
	var err error
	if r.Sources, err = s.store.ListSources(ctx); err != nil {
		return r, err
	}
	if r.Items, err = s.store.ListItems(ctx); err != nil {
		return r, err
	}
	r.Assignments, err = s.store.ListAssignments(ctx)
	return r, err
}

// AddSource reads a repository, or the page of a directory or file on its
// forge, and keeps what it has of the source's kind.
func (s *Service) AddSource(ctx context.Context, src Source) (Source, error) {
	src = Source{Kind: src.Kind, ProjectID: src.ProjectID, URL: strings.TrimSpace(src.URL), Ref: strings.TrimSpace(src.Ref), Dir: src.Dir}
	if src.Kind != Skill && src.Kind != Doc {
		return src, fmt.Errorf("a source is of skills or docs, not of %q: %w", src.Kind, core.ErrInvalid)
	}
	repo, rest, file, page := forgePage(src.URL)
	if page {
		src.URL = repo
	}
	if err := checkURL(src.URL); err != nil {
		return src, err
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	refs, err := s.repos.Refs(ctx, src.URL)
	if err != nil {
		return src, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	if page {
		ref, dir := splitRef(rest, refs)
		if file && src.Kind == Skill {
			dir = strings.TrimSuffix(strings.TrimSuffix(dir, skillFile), "/")
		}
		if src.Ref == "" {
			src.Ref = ref
		}
		if src.Dir == "" {
			src.Dir = dir
		}
	}
	if src.Dir, err = cleanDir(src.Dir); err != nil {
		return src, err
	}
	if src.Commit, err = commitOf(refs, src.Ref); err != nil {
		return src, err
	}
	found, skipped, err := s.read(ctx, src, src.Commit)
	if err != nil {
		return src, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	if len(found) == 0 {
		what := "no markdown file"
		if src.Kind == Skill {
			what = "no directory with a SKILL.md"
		}
		return src, fmt.Errorf("there is %s there: %w", what, core.ErrInvalid)
	}
	src.Skipped, src.CheckedAt = skipped, s.now()
	err = s.commit(ctx, func(ctx context.Context) error {
		all, err := s.store.ListSources(ctx)
		if err != nil {
			return err
		}
		for _, o := range all {
			if o.Kind == src.Kind && o.ProjectID == src.ProjectID && o.URL == src.URL && o.Ref == src.Ref && o.Dir == src.Dir {
				return fmt.Errorf("this source is there already: %w", core.ErrConflict)
			}
		}
		if err := s.store.CreateSource(ctx, &src); err != nil {
			return err
		}
		return s.take(ctx, src, src.Commit, found)
	})
	return src, err
}

func (s *Service) read(ctx context.Context, src Source, commit string) ([]Content, []string, error) {
	t, err := s.repos.Open(ctx, src.URL, commit)
	if err != nil {
		return nil, nil, err
	}
	defer t.Close()
	return read(ctx, t, src)
}

// take makes a source's items those found at a commit.
func (s *Service) take(ctx context.Context, src Source, commit string, found []Content) error {
	have, err := s.itemsOf(ctx, src.ID)
	if err != nil {
		return err
	}
	for _, c := range found {
		i, ok := have[c.Path]
		delete(have, c.Path)
		if ok && i.Hash == c.Hash() {
			continue
		}
		if !ok {
			i = Item{Kind: src.Kind, SourceID: src.ID, Path: c.Path, Name: c.Name, Description: c.Description}
			if err := s.store.CreateItem(ctx, &i); err != nil {
				return err
			}
		}
		if err := s.store.PutVersion(ctx, i.ID, commit, c); err != nil {
			return err
		}
	}
	for _, i := range have {
		if err := s.store.DeleteItem(ctx, i.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) itemsOf(ctx context.Context, sourceID int64) (map[string]Item, error) {
	all, err := s.store.ListItems(ctx)
	out := map[string]Item{}
	for _, i := range all {
		if i.SourceID == sourceID {
			out[i.Path] = i
		}
	}
	return out, err
}

// Run checks the sources now and every few minutes, until ctx ends.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(checkEvery)
	defer t.Stop()
	for {
		srcs, err := s.store.ListSources(ctx)
		if err != nil {
			s.log.Error("list knowledge sources", "err", err)
		}
		for _, src := range srcs {
			if err := s.Check(ctx, src.ID); err != nil && ctx.Err() == nil {
				s.log.Warn("check knowledge source", "source", src.ID, "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Check looks whether a source's branch has changed it. Documents are
// taken at once; skills, which tell agents what to do, wait for the
// person. When the repository cannot be read, all stays as it was and the
// source says why.
func (s *Service) Check(ctx context.Context, id int64) error {
	src, err := s.store.GetSource(ctx, id)
	if err != nil {
		return err
	}
	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	next, found, err := s.look(readCtx, src)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	next.Error = ""
	if err != nil {
		next, found = src, nil
		next.Error = err.Error()
	}
	next.CheckedAt = s.now()
	return s.settle(ctx, src, next, found)
}

// look finds what a check changes of a source: found is what to take,
// nil when there is nothing.
func (s *Service) look(ctx context.Context, src Source) (next Source, found []Content, err error) {
	refs, err := s.repos.Refs(ctx, src.URL)
	if err != nil {
		return src, nil, err
	}
	commit, err := commitOf(refs, src.Ref)
	if err != nil {
		return src, nil, err
	}
	next = src
	switch commit {
	case src.Commit:
		next.Update = ""
		return next, nil, nil
	case src.Update:
		return next, nil, nil
	}
	found, skipped, err := s.read(ctx, src, commit)
	if err != nil {
		return src, nil, err
	}
	have, err := s.itemsOf(ctx, src.ID)
	if err != nil {
		return src, nil, err
	}
	if src.Kind == Skill && differs(have, found) {
		next.Update = commit
		return next, nil, nil
	}
	next.Commit, next.Update, next.Skipped = commit, "", skipped
	return next, append([]Content{}, found...), nil
}

func differs(have map[string]Item, found []Content) bool {
	for _, c := range found {
		if i, ok := have[c.Path]; !ok || i.Hash != c.Hash() {
			return true
		}
	}
	return len(have) != len(found)
}

// settle keeps what came of reading a source, unless it changed
// meanwhile: the next check sees it as it is then.
func (s *Service) settle(ctx context.Context, was, next Source, found []Content) error {
	return s.commit(ctx, func(ctx context.Context) error {
		cur, err := s.store.LockSource(ctx, was.ID)
		if errors.Is(err, core.ErrNotFound) || err == nil && (cur.Commit != was.Commit || cur.Update != was.Update) {
			return nil
		}
		if err != nil {
			return err
		}
		next.ProjectID = cur.ProjectID
		if err := s.store.UpdateSource(ctx, next); err != nil || found == nil {
			return err
		}
		return s.take(ctx, next, next.Commit, found)
	})
}

// Update takes the update that waits, as the person saw it.
func (s *Service) Update(ctx context.Context, id int64, commit string) error {
	src, found, skipped, err := s.waiting(ctx, id)
	if err != nil {
		return err
	}
	if commit != src.Update {
		return fmt.Errorf("the source has a later update: look at that one: %w", core.ErrConflict)
	}
	next := src
	next.Commit, next.Update, next.Skipped, next.Error = src.Update, "", skipped, ""
	return s.settle(ctx, src, next, found)
}

// Changes is the update that waits: what it does to the source's items.
func (s *Service) Changes(ctx context.Context, id int64) ([]Change, error) {
	src, found, _, err := s.waiting(ctx, id)
	if err != nil {
		return nil, err
	}
	have, err := s.itemsOf(ctx, id)
	if err != nil {
		return nil, err
	}
	out := []Change{}
	for _, c := range found {
		i, ok := have[c.Path]
		delete(have, c.Path)
		if ok && i.Hash == c.Hash() {
			continue
		}
		ch := Change{Path: c.Path, Name: c.Name, How: Changed}
		var before []File
		if !ok {
			ch.How = Added
		} else if before, err = s.store.Files(ctx, i.VersionID); err != nil {
			return nil, err
		}
		ch.Files = compare(before, c.Files)
		out = append(out, ch)
	}
	for _, i := range sortedItems(have) {
		out = append(out, Change{Path: i.Path, Name: i.Name, How: Removed, Files: []FileChange{}})
	}
	s.log.Debug("knowledge update", "source", src.ID, "changes", len(out))
	return out, nil
}

// waiting reads the update a source waits with.
func (s *Service) waiting(ctx context.Context, id int64) (Source, []Content, []string, error) {
	src, err := s.store.GetSource(ctx, id)
	if err != nil {
		return src, nil, nil, err
	}
	if src.Update == "" {
		return src, nil, nil, fmt.Errorf("the source has no update: %w", core.ErrConflict)
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	found, skipped, err := s.read(ctx, src, src.Update)
	return src, append([]Content{}, found...), skipped, err
}

func (s *Service) RemoveSource(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error { return s.store.DeleteSource(ctx, id) })
}

// ShareSource lets every project see a project's source. What it was
// given to stays.
func (s *Service) ShareSource(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error {
		src, err := s.store.LockSource(ctx, id)
		if err != nil {
			return err
		}
		src.ProjectID = 0
		return s.store.UpdateSource(ctx, src)
	})
}

// Item is an item with its files.
func (s *Service) Item(ctx context.Context, id int64) (Item, []File, error) {
	i, err := s.store.GetItem(ctx, id)
	if err != nil {
		return i, nil, err
	}
	fs, err := s.store.Files(ctx, i.VersionID)
	return i, fs, err
}

// Write creates an item written in uniflow (ID 0), or replaces its text.
func (s *Service) Write(ctx context.Context, i Item, text string) (Item, error) {
	if i.ID != 0 {
		cur, err := s.own(ctx, i.ID)
		if err != nil {
			return i, err
		}
		cur.Name = i.Name
		i = cur
	}
	if i.Kind != Skill && i.Kind != Doc {
		return i, fmt.Errorf("an item is a skill or a doc, not %q: %w", i.Kind, core.ErrInvalid)
	}
	c, err := written(i.Kind, i.Name, text)
	if err != nil {
		return i, err
	}
	i.Name, i.Description, i.Path, i.SourceID = c.Name, c.Description, "", 0
	err = s.commit(ctx, func(ctx context.Context) error {
		if i.ID == 0 {
			if err := s.store.CreateItem(ctx, &i); err != nil {
				return err
			}
		}
		if err := s.store.PutVersion(ctx, i.ID, "", c); err != nil {
			return err
		}
		i, err = s.store.GetItem(ctx, i.ID)
		return err
	})
	return i, err
}

// own is an item written in uniflow; a source's is the repository's to
// change.
func (s *Service) own(ctx context.Context, id int64) (Item, error) {
	i, err := s.store.GetItem(ctx, id)
	if err == nil && i.SourceID != 0 {
		err = fmt.Errorf("%s belongs to its source: %w", i.Name, core.ErrConflict)
	}
	return i, err
}

func (s *Service) RemoveItem(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error {
		if _, err := s.own(ctx, id); err != nil {
			return err
		}
		return s.store.DeleteItem(ctx, id)
	})
}

// ShareItem lets every project see an item written for one.
func (s *Service) ShareItem(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error {
		if _, err := s.own(ctx, id); err != nil {
			return err
		}
		return s.store.ShareItem(ctx, id)
	})
}

// Assign gives an item or a source to a persona, a team, or a persona in
// one project; given already, it changes how.
func (s *Service) Assign(ctx context.Context, a Assignment) (Assignment, error) {
	a.ID = 0
	if (a.ItemID == 0) == (a.SourceID == 0) {
		return a, fmt.Errorf("give an item or a source: %w", core.ErrInvalid)
	}
	if a.Persona == "" && a.ProjectID == 0 {
		return a, fmt.Errorf("give it to a persona, a project or both: %w", core.ErrInvalid)
	}
	err := s.commit(ctx, func(ctx context.Context) error {
		kind, project, err := s.assigned(ctx, a)
		if err != nil {
			return err
		}
		if project != 0 && project != a.ProjectID {
			return fmt.Errorf("only its own project sees it: make it global first: %w", core.ErrInvalid)
		}
		if kind == Skill {
			a.Always = false // agents load skills themselves
		}
		return s.store.PutAssignment(ctx, &a)
	})
	return a, err
}

// assigned is the kind and the project of what an assignment gives.
func (s *Service) assigned(ctx context.Context, a Assignment) (Kind, int64, error) {
	if a.SourceID != 0 {
		src, err := s.store.GetSource(ctx, a.SourceID)
		return src.Kind, src.ProjectID, err
	}
	i, err := s.store.GetItem(ctx, a.ItemID)
	return i.Kind, i.ProjectID, err
}

func (s *Service) Unassign(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error { return s.store.DeleteAssignment(ctx, id) })
}
