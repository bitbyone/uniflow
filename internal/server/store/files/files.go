// Package files keeps uniflow's configuration as YAML files in a
// directory (~/.config/uniflow): settings, personas, envs, projects,
// workers.
// They are read on every access, so hand edits apply too, and written
// atomically, readable only by the user.
package files

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

const (
	settingsFile = "settings.yaml"
	personasFile = "personas.yaml"
	envsFile     = "envs.yaml"
	projectsFile = "projects.yaml"
	workersFile  = "workers.yaml"
)

type Store struct {
	dir string
	mu  sync.Mutex
	now func() time.Time
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("config directory: %w", err)
	}
	return &Store{dir: dir, now: time.Now}, nil
}

type txKey struct{}

// InTx serializes fn with every other change. Each write lands on disk
// at once; there is no rollback.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if ctx.Value(txKey{}) != nil {
		return fn(ctx)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return fn(context.WithValue(ctx, txKey{}, true))
}

func (s *Store) lock(ctx context.Context) func() {
	if ctx.Value(txKey{}) != nil {
		return func() {}
	}
	s.mu.Lock()
	return s.mu.Unlock
}

func load[T any](s *Store, name string) (T, error) {
	var v T
	b, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	if err := yaml.Unmarshal(b, &v); err != nil {
		return v, fmt.Errorf("%s: %w", filepath.Join(s.dir, name), err)
	}
	return v, nil
}

func save[T any](s *Store, name string, v T) error {
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, "."+name+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(s.dir, name))
}

// config.Store

func (s *Store) GetSettings(ctx context.Context) (config.Settings, error) {
	defer s.lock(ctx)()
	return load[config.Settings](s, settingsFile)
}

func (s *Store) SaveSettings(ctx context.Context, v config.Settings) error {
	defer s.lock(ctx)()
	return save(s, settingsFile, v)
}

func (s *Store) ListPersonas(ctx context.Context) ([]config.Persona, error) {
	defer s.lock(ctx)()
	return load[[]config.Persona](s, personasFile)
}

func (s *Store) GetPersona(ctx context.Context, name string) (config.Persona, error) {
	ps, err := s.ListPersonas(ctx)
	for _, p := range ps {
		if p.Name == name {
			return p, nil
		}
	}
	return config.Persona{}, cmp.Or(err, fmt.Errorf("persona %s: %w", name, core.ErrNotFound))
}

func (s *Store) UpsertPersona(ctx context.Context, p config.Persona) error {
	defer s.lock(ctx)()
	ps, err := load[[]config.Persona](s, personasFile)
	if err != nil {
		return err
	}
	p.UpdatedAt = s.now()
	ps = upsert(ps, p, func(x config.Persona) bool { return x.Name == p.Name })
	slices.SortFunc(ps, func(a, b config.Persona) int { return cmp.Compare(a.Name, b.Name) })
	return save(s, personasFile, ps)
}

func (s *Store) ListEnvs(ctx context.Context) ([]config.Env, error) {
	defer s.lock(ctx)()
	return load[[]config.Env](s, envsFile)
}

func (s *Store) GetEnv(ctx context.Context, name string) (config.Env, error) {
	es, err := s.ListEnvs(ctx)
	for _, e := range es {
		if e.Name == name {
			return e, nil
		}
	}
	return config.Env{}, cmp.Or(err, fmt.Errorf("env %s: %w", name, core.ErrNotFound))
}

func (s *Store) UpsertEnv(ctx context.Context, e config.Env) error {
	defer s.lock(ctx)()
	es, err := load[[]config.Env](s, envsFile)
	if err != nil {
		return err
	}
	e.UpdatedAt = s.now()
	es = upsert(es, e, func(x config.Env) bool { return x.Name == e.Name })
	slices.SortFunc(es, func(a, b config.Env) int { return cmp.Compare(a.Name, b.Name) })
	return save(s, envsFile, es)
}

func (s *Store) DeleteEnv(ctx context.Context, name string) error {
	defer s.lock(ctx)()
	es, err := load[[]config.Env](s, envsFile)
	if err != nil {
		return err
	}
	n := len(es)
	es = slices.DeleteFunc(es, func(e config.Env) bool { return e.Name == name })
	if len(es) == n {
		return fmt.Errorf("env %s: %w", name, core.ErrNotFound)
	}
	return save(s, envsFile, es)
}

// projects.Store

// projectsDoc keeps the next id, so that ids are never reused: tasks in
// the state store refer to them.
type projectsDoc struct {
	NextID   int64              `yaml:"next_id"`
	Projects []projects.Project `yaml:"projects"`
}

func (s *Store) CreateProject(ctx context.Context, p *projects.Project) error {
	defer s.lock(ctx)()
	doc, err := load[projectsDoc](s, projectsFile)
	if err != nil {
		return err
	}
	doc.NextID = max(doc.NextID, 1)
	p.ID, p.CreatedAt = doc.NextID, s.now()
	doc.NextID++
	doc.Projects = append(doc.Projects, *p)
	return save(s, projectsFile, doc)
}

func (s *Store) UpdateProject(ctx context.Context, p projects.Project) error {
	defer s.lock(ctx)()
	doc, err := load[projectsDoc](s, projectsFile)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(doc.Projects, func(x projects.Project) bool { return x.ID == p.ID })
	if i < 0 {
		return fmt.Errorf("project %d: %w", p.ID, core.ErrNotFound)
	}
	p.CreatedAt = doc.Projects[i].CreatedAt
	doc.Projects[i] = p
	return save(s, projectsFile, doc)
}

func (s *Store) GetProject(ctx context.Context, id int64) (projects.Project, error) {
	return s.findProject(ctx, func(p projects.Project) bool { return p.ID == id }, fmt.Sprint(id))
}

func (s *Store) ListProjects(ctx context.Context) ([]projects.Project, error) {
	defer s.lock(ctx)()
	doc, err := load[projectsDoc](s, projectsFile)
	return doc.Projects, err
}

func (s *Store) ProjectBySlackChannel(ctx context.Context, channel string) (projects.Project, error) {
	return s.findProject(ctx, func(p projects.Project) bool { return channel != "" && p.SlackChannel == channel }, "of channel "+channel)
}

func (s *Store) findProject(ctx context.Context, match func(projects.Project) bool, what string) (projects.Project, error) {
	ps, err := s.ListProjects(ctx)
	if i := slices.IndexFunc(ps, match); i >= 0 {
		return ps[i], nil
	}
	return projects.Project{}, cmp.Or(err, fmt.Errorf("project %s: %w", what, core.ErrNotFound))
}

// fleet.Store

func (s *Store) UpsertWorker(ctx context.Context, w fleet.Worker) error {
	defer s.lock(ctx)()
	ws, err := load[[]fleet.Worker](s, workersFile)
	if err != nil {
		return err
	}
	ws = upsert(ws, w, func(x fleet.Worker) bool { return x.ID == w.ID })
	slices.SortFunc(ws, func(a, b fleet.Worker) int { return cmp.Compare(a.ID, b.ID) })
	return save(s, workersFile, ws)
}

func (s *Store) GetWorker(ctx context.Context, id string) (fleet.Worker, error) {
	ws, err := s.ListWorkers(ctx)
	if i := slices.IndexFunc(ws, func(w fleet.Worker) bool { return w.ID == id }); i >= 0 {
		return ws[i], nil
	}
	return fleet.Worker{}, cmp.Or(err, fmt.Errorf("worker %s: %w", id, core.ErrNotFound))
}

func (s *Store) ListWorkers(ctx context.Context) ([]fleet.Worker, error) {
	defer s.lock(ctx)()
	return load[[]fleet.Worker](s, workersFile)
}

func (s *Store) DeleteWorker(ctx context.Context, id string) error {
	defer s.lock(ctx)()
	ws, err := load[[]fleet.Worker](s, workersFile)
	if err != nil {
		return err
	}
	n := len(ws)
	ws = slices.DeleteFunc(ws, func(w fleet.Worker) bool { return w.ID == id })
	if len(ws) == n {
		return fmt.Errorf("worker %s: %w", id, core.ErrNotFound)
	}
	return save(s, workersFile, ws)
}

func upsert[T any](list []T, v T, same func(T) bool) []T {
	if i := slices.IndexFunc(list, same); i >= 0 {
		list[i] = v
		return list
	}
	return append(list, v)
}
