// Package files reads the configuration uniflow kept as YAML files in its
// directory (~/.config/uniflow) before PostgreSQL held it (ADR 0021), to
// import it once; then it puts the files aside.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/store/sealed"
)

const (
	settingsFile = "settings.yaml"
	personasFile = "personas.yaml"
	projectsFile = "projects.yaml"
	workersFile  = "workers.yaml"
	tokensFile   = "tokens.yaml"
)

// Imported is the suffix a file read takes once imported.
const Imported = ".imported"

// Configuration is what the files held.
type Configuration struct {
	Settings      config.Settings
	Personas      []Persona
	Projects      []projects.Project
	NextProjectID int64
	Workers       []fleet.Worker
	// Tokens are opened with the directory's key.
	Tokens []fleet.Token
}

// Persona is a persona as the files kept it, with the template it was
// told.
type Persona struct {
	config.Persona `yaml:",inline"`
	PromptTemplate string `yaml:"prompt_template"`
}

// Read reads a directory's configuration; ok is false when it holds none.
func Read(dir string, box *sealed.Box) (c Configuration, ok bool, err error) {
	for _, name := range files() {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			ok = true
		}
	}
	if !ok {
		return c, false, nil
	}
	var doc struct {
		NextID   int64              `yaml:"next_id"`
		Projects []projects.Project `yaml:"projects"`
	}
	errs := []error{
		load(dir, settingsFile, &c.Settings),
		load(dir, personasFile, &c.Personas),
		load(dir, projectsFile, &doc),
		load(dir, workersFile, &c.Workers),
		load(dir, tokensFile, &c.Tokens),
	}
	c.Projects, c.NextProjectID = doc.Projects, doc.NextID
	for i := range c.Tokens {
		v, err := box.Open(c.Tokens[i].Value)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: the %s token: %w", filepath.Join(dir, tokensFile), c.Tokens[i].Key(), err))
		}
		c.Tokens[i].Value = v
	}
	return c, true, errors.Join(errs...)
}

// PutAside renames the files read, so that they are not imported again,
// nor taken for uniflow's configuration.
func PutAside(dir string) error {
	var errs []error
	for _, name := range files() {
		path := filepath.Join(dir, name)
		if err := os.Rename(path, path+Imported); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func files() []string {
	return []string{settingsFile, personasFile, projectsFile, workersFile, tokensFile}
}

func load(dir, name string, v any) error {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", filepath.Join(dir, name), err)
	}
	return nil
}
