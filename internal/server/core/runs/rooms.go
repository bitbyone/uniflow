package runs

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

const (
	// listed is how many threads list_threads says.
	listed = 40
	// readable is how much of a thread or a document a tool gives, in
	// bytes: more would fill the agent's context.
	readable = 40_000
)

// named is the project or the room of a name.
func (s *Service) named(ctx context.Context, name string) (projects.Project, error) {
	ps, err := s.Projects.List(ctx)
	if err != nil {
		return projects.Project{}, err
	}
	var names []string
	for _, p := range ps {
		if strings.EqualFold(p.Name, strings.TrimSpace(name)) {
			return p, nil
		}
		names = append(names, p.Name)
	}
	return projects.Project{}, fmt.Errorf("there is no project %s; there are %s", name, strings.Join(names, ", "))
}

// listThreads are the latest threads, a line each.
func (s *Service) listThreads(ctx context.Context, a protocol.ListThreadsArgs) (string, error) {
	var f threads.Filter
	if a.Project != "" {
		p, err := s.named(ctx, a.Project)
		if err != nil {
			return "", err
		}
		f.ProjectID = p.ID
	}
	ps, err := s.Projects.List(ctx)
	if err != nil {
		return "", err
	}
	in := map[int64]string{}
	for _, p := range ps {
		in[p.ID] = p.Name
	}
	ts, err := s.Threads.List(ctx, f)
	if err != nil {
		return "", err
	}
	if a.Active {
		ts = slices.DeleteFunc(ts, func(t threads.Thread) bool { return !t.State.Active() })
	}
	if len(ts) == 0 {
		return "No threads.", nil
	}
	var b strings.Builder
	for i, t := range ts {
		if i == listed {
			fmt.Fprintf(&b, "… and %d older ones", len(ts)-listed)
			break
		}
		fmt.Fprintf(&b, "#%d %s · %s · led by %s · %s · %s", t.ID, in[t.ProjectID], t.State, cmp.Or(t.Lead, "no one yet"), t.UpdatedAt.Format("2006-01-02 15:04"), t.Title)
		if t.StatusText != "" {
			b.WriteString(" · " + t.StatusText)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// readThread is a thread and its messages.
func (s *Service) readThread(ctx context.Context, id int64) (string, error) {
	t, err := s.Threads.Get(ctx, id)
	if err != nil {
		return "", err
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return "", err
	}
	ms, err := s.Threads.Messages(ctx, id, 0)
	if err != nil {
		return "", err
	}
	head := fmt.Sprintf("Thread #%d of %s %s: %s\nState: %s. Begun by %s, led by %s.\n\n", t.ID, p.What(), p.Name, t.Title, t.State, t.CreatedBy, cmp.Or(t.Lead, "no one yet"))
	return head + latest(transcript(ms), readable), nil
}

// readKnowledge is a skill or a document, or, with none named, all there
// are.
func (s *Service) readKnowledge(ctx context.Context, id int64) (string, error) {
	if id == 0 {
		reg, err := s.Knowledge.Registry(ctx)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		for _, i := range reg.Items {
			fmt.Fprintf(&b, "%d · %s · %s · %s\n", i.ID, i.Kind, i.Name, i.Description)
		}
		return cmp.Or(strings.TrimRight(b.String(), "\n"), "There are no skills and no documents yet."), nil
	}
	i, files, err := s.Knowledge.Item(ctx, id)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s: %s\n", i.Kind, i.Name, i.Description)
	for _, f := range files {
		if !utf8.Valid(f.Data) {
			fmt.Fprintf(&b, "\n--- %s (not text)\n", f.Path)
			continue
		}
		fmt.Fprintf(&b, "\n--- %s\n%s\n", f.Path, f.Data)
	}
	text := b.String()
	if len(text) > readable {
		text = strings.ToValidUTF8(text[:readable], "") + "\n… cut here"
	}
	return text, nil
}

// latest is the end of a text, all of it when it fits.
func latest(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return "… earlier messages left out\n" + strings.ToValidUTF8(text[len(text)-n:], "")
}

// startThread gives a project's team something to do.
func (s *Service) startThread(ctx context.Context, r Run, from threads.Author, a protocol.StartThreadArgs) (string, error) {
	p, err := s.named(ctx, a.Project)
	if err != nil {
		return "", err
	}
	if p.Room {
		return "", fmt.Errorf("%s is a room: work is done in projects", p.Name)
	}
	if a.Lead != "" && !p.Member(a.Lead) {
		return "", fmt.Errorf("%s is not on project %s's team; it is %s", a.Lead, p.Name, strings.Join(p.Members(), ", "))
	}
	t, err := s.Threads.Open(ctx, threads.NewThread{ProjectID: p.ID, Text: a.Text, Lead: a.Lead, Flow: a.Flow, From: &from, FromThread: r.ThreadID})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Thread #%d is started in %s. How it ends is told in this thread; there is no need to wait for it.", t.ID, p.Name), nil
}

// ThreadEnded tells a room's thread what came of one started from it. Its
// lead reads it if at work, and is not woken by it otherwise.
func (s *Service) ThreadEnded(ctx context.Context, t threads.Thread, from threads.Author, what string) error {
	tm, err := s.team(ctx, t.FromThread)
	if err != nil {
		return err
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return err
	}
	text := fmt.Sprintf("Thread #%d in %s, %s, is %s:\n%s", t.ID, p.Name, t.Title, strings.ToLower(string(t.State)), what)
	if _, err := s.Threads.Note(ctx, t.FromThread, from, tm.lead, threads.KindResult, text); err != nil {
		return err
	}
	if _, atWork, err := s.activeRunOf(ctx, t.FromThread, tm.lead); err != nil || !atWork {
		return err
	}
	return s.reach(ctx, tm, tm.lead, from.DisplayName)
}
