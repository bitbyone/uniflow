package memstore

import (
	"context"
	"maps"
	"slices"

	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
)

// knowledge.Store. Versions are kept for good: it all goes with the test.

type version struct {
	id     int64
	commit string
	knowledge.Content
}

func (s *Store) ListSources(ctx context.Context) ([]knowledge.Source, error) {
	return with(s, ctx, func(d *data) ([]knowledge.Source, error) { return sorted(d.sources, nil), nil })
}

func (s *Store) GetSource(ctx context.Context, id int64) (knowledge.Source, error) {
	return with(s, ctx, func(d *data) (knowledge.Source, error) { return get(d.sources, id, "source") })
}

func (s *Store) LockSource(ctx context.Context, id int64) (knowledge.Source, error) {
	return s.GetSource(ctx, id)
}

func (s *Store) CreateSource(ctx context.Context, v *knowledge.Source) error {
	return do(s, ctx, func(d *data) error {
		v.ID, v.CreatedAt = d.next(), s.now()
		d.sources[v.ID] = *v
		return nil
	})
}

func (s *Store) UpdateSource(ctx context.Context, v knowledge.Source) error {
	return do(s, ctx, func(d *data) error { return put(d.sources, v.ID, v, "source") })
}

func (s *Store) DeleteSource(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.sources, id, "source"); err != nil {
			return err
		}
		delete(d.sources, id)
		maps.DeleteFunc(d.assignments, func(_ int64, a knowledge.Assignment) bool {
			return a.SourceID == id || a.ItemID != 0 && d.items[a.ItemID].SourceID == id
		})
		maps.DeleteFunc(d.items, func(_ int64, i knowledge.Item) bool { return i.SourceID == id })
		return nil
	})
}

// whole is an item with what its source and its version say of it.
func (d *data) whole(i knowledge.Item) knowledge.Item {
	if i.SourceID != 0 {
		i.ProjectID = d.sources[i.SourceID].ProjectID
	}
	if v, ok := d.versions[i.VersionID]; ok {
		i.Name, i.Description, i.Hash, i.Commit, i.Size = v.Name, v.Description, v.Hash(), v.commit, v.Size()
	}
	return i
}

func (s *Store) ListItems(ctx context.Context) ([]knowledge.Item, error) {
	return with(s, ctx, func(d *data) ([]knowledge.Item, error) {
		out := sorted(d.items, nil)
		for i := range out {
			out[i] = d.whole(out[i])
		}
		return out, nil
	})
}

func (s *Store) GetItem(ctx context.Context, id int64) (knowledge.Item, error) {
	return with(s, ctx, func(d *data) (knowledge.Item, error) {
		i, err := get(d.items, id, "item")
		return d.whole(i), err
	})
}

func (s *Store) CreateItem(ctx context.Context, i *knowledge.Item) error {
	return do(s, ctx, func(d *data) error {
		i.ID = d.next()
		d.items[i.ID] = *i
		return nil
	})
}

func (s *Store) ShareItem(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		i, err := get(d.items, id, "item")
		if err != nil {
			return err
		}
		i.ProjectID = 0
		d.items[id] = i
		return nil
	})
}

func (s *Store) DeleteItem(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.items, id, "item"); err != nil {
			return err
		}
		delete(d.items, id)
		maps.DeleteFunc(d.assignments, func(_ int64, a knowledge.Assignment) bool { return a.ItemID == id })
		return nil
	})
}

func (s *Store) PutVersion(ctx context.Context, itemID int64, commit string, c knowledge.Content) error {
	return do(s, ctx, func(d *data) error {
		i, err := get(d.items, itemID, "item")
		if err != nil {
			return err
		}
		i.VersionID, i.UpdatedAt = d.next(), s.now()
		d.items[itemID] = i
		d.versions[i.VersionID] = version{id: i.VersionID, commit: commit, Content: c}
		return nil
	})
}

func (s *Store) Files(ctx context.Context, versionID int64) ([]knowledge.File, error) {
	return with(s, ctx, func(d *data) ([]knowledge.File, error) { return slices.Clone(d.versions[versionID].Files), nil })
}

func (s *Store) ListAssignments(ctx context.Context) ([]knowledge.Assignment, error) {
	return with(s, ctx, func(d *data) ([]knowledge.Assignment, error) { return sorted(d.assignments, nil), nil })
}

func (s *Store) PutAssignment(ctx context.Context, a *knowledge.Assignment) error {
	return do(s, ctx, func(d *data) error {
		for id, o := range d.assignments {
			if o.ItemID == a.ItemID && o.SourceID == a.SourceID && o.Persona == a.Persona && o.ProjectID == a.ProjectID {
				a.ID = id
			}
		}
		if a.ID == 0 {
			a.ID = d.next()
		}
		d.assignments[a.ID] = *a
		return nil
	})
}

func (s *Store) DeleteAssignment(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.assignments, id, "assignment"); err != nil {
			return err
		}
		delete(d.assignments, id)
		return nil
	})
}

func (s *Store) PutGiven(ctx context.Context, runID int64, given []knowledge.Given) error {
	return do(s, ctx, func(d *data) error { d.given[runID] = slices.Clone(given); return nil })
}

func (s *Store) ListGiven(ctx context.Context, runID int64) ([]knowledge.Given, error) {
	return with(s, ctx, func(d *data) ([]knowledge.Given, error) { return slices.Clone(d.given[runID]), nil })
}
