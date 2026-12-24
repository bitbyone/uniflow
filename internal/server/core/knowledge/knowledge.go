// Package knowledge holds the skills and documents agents work with: read
// from repositories or written in uniflow, for every project or one, and
// given to personas and teams (ADR 0022).
package knowledge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// Kind is what an item is to an agent.
type Kind string

const (
	// Skill is a directory with a SKILL.md, which agents load themselves.
	Skill Kind = "skill"
	// Doc is a markdown file.
	Doc Kind = "doc"
)

// Source is a repository skills or documents are read from: the branch it
// follows and the directory it is limited to.
type Source struct {
	ID   int64 `json:"id"`
	Kind Kind  `json:"kind"`
	// ProjectID is the one project that sees it; 0 is every project.
	ProjectID int64  `json:"project_id"`
	URL       string `json:"url"`
	// Ref is a branch, a tag or a commit; "" the default branch.
	Ref string `json:"ref"`
	Dir string `json:"dir"`
	// Commit is the one its items are of.
	Commit string `json:"commit"`
	// Update is a later commit that changes its skills, waiting for the
	// person to take it; "" when there is none. Documents never wait.
	Update string `json:"update"`
	// Skipped says what was left out of it, and why.
	Skipped   []string  `json:"skipped"`
	CheckedAt time.Time `json:"checked_at"`
	// Error is why the last check failed; the items stay as they were.
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"created_at"`
}

// Item is a skill or a document, as it is now.
type Item struct {
	ID   int64 `json:"id"`
	Kind Kind  `json:"kind"`
	// SourceID is the source it comes from; 0 when written in uniflow.
	SourceID int64 `json:"source_id"`
	// ProjectID is the one project that sees it, its source's if it has
	// one; 0 is every project.
	ProjectID int64 `json:"project_id"`
	// Path is where its source has it, a skill's directory or a document's
	// file.
	Path        string    `json:"path"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	VersionID   int64     `json:"version_id"`
	Hash        string    `json:"hash"`
	Commit      string    `json:"commit"`
	Size        int64     `json:"size"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// File is a file of an item. A document has one.
type File struct {
	Path       string
	Data       []byte
	Executable bool
}

// Content is an item as read or written, before it is kept.
type Content struct {
	Path        string
	Name        string
	Description string
	Files       []File
}

// Hash tells one version of an item from another.
func (c Content) Hash() string {
	h := sha256.New()
	fmt.Fprintf(h, "%q %q\n", c.Name, c.Description)
	for _, f := range c.Files {
		fmt.Fprintf(h, "%q %t %d\n", f.Path, f.Executable, len(f.Data))
		h.Write(f.Data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Size is how many bytes its files have.
func (c Content) Size() int64 {
	var n int64
	for _, f := range c.Files {
		n += int64(len(f.Data))
	}
	return n
}

// Assignment gives an item, or all of a source, to a persona in every
// project, to a project's whole team, or to a persona in one project.
type Assignment struct {
	ID        int64  `json:"id"`
	ItemID    int64  `json:"item_id"`
	SourceID  int64  `json:"source_id"`
	Persona   string `json:"persona"`
	ProjectID int64  `json:"project_id"`
	// Always puts documents in the prompt itself; otherwise the agent is
	// told of them and reads what it needs.
	Always bool `json:"always"`
}

// Given is an item a run got, in the version it got.
type Given struct {
	VersionID   int64  `json:"version_id"`
	Kind        Kind   `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Path is where the run has it, in the directory its agent starts in.
	Path   string `json:"path"`
	Commit string `json:"commit"`
	Hash   string `json:"hash"`
	Always bool   `json:"always"`
	Size   int64  `json:"size"`
}

// Store keeps it all.
type Store interface {
	ListSources(ctx context.Context) ([]Source, error)
	GetSource(ctx context.Context, id int64) (Source, error)
	// LockSource is GetSource, holding the source until the transaction
	// ends.
	LockSource(ctx context.Context, id int64) (Source, error)
	CreateSource(ctx context.Context, s *Source) error
	UpdateSource(ctx context.Context, s Source) error
	// DeleteSource removes a source with its items and their assignments.
	DeleteSource(ctx context.Context, id int64) error

	ListItems(ctx context.Context) ([]Item, error)
	GetItem(ctx context.Context, id int64) (Item, error)
	CreateItem(ctx context.Context, i *Item) error
	// ShareItem takes an item written in uniflow out of its project.
	ShareItem(ctx context.Context, id int64) error
	DeleteItem(ctx context.Context, id int64) error
	// PutVersion makes c the item's version as of a commit, its name and
	// description with it. The one before stays only if a run got it.
	PutVersion(ctx context.Context, itemID int64, commit string, c Content) error
	Files(ctx context.Context, versionID int64) ([]File, error)

	ListAssignments(ctx context.Context) ([]Assignment, error)
	// PutAssignment creates one, or changes the one there is of the same
	// thing to the same target.
	PutAssignment(ctx context.Context, a *Assignment) error
	DeleteAssignment(ctx context.Context, id int64) error

	// PutGiven keeps what a run gets, instead of what it had before.
	PutGiven(ctx context.Context, runID int64, given []Given) error
	ListGiven(ctx context.Context, runID int64) ([]Given, error)
}

// Repositories reads git repositories. Implemented by gitrepo.
type Repositories interface {
	// Refs are the commits of a repository's branches and tags by name,
	// and of its default branch by "".
	Refs(ctx context.Context, url string) (map[string]string, error)
	// Open reads a repository at a commit.
	Open(ctx context.Context, url, commit string) (Tree, error)
}

// Tree is a repository's files at a commit.
type Tree interface {
	Entries() []Entry
	// Read returns the contents of the files at paths.
	Read(ctx context.Context, paths []string) (map[string][]byte, error)
	Close() error
}

// Entry is a regular file of a tree.
type Entry struct {
	Path       string
	Size       int64
	Executable bool
}
