package knowledge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// How much of a repository is taken: what is larger is no skill or
// document an agent is served by.
const (
	maxSkillFiles = 500
	maxSkillSize  = 16 << 20
	maxDocSize    = 1 << 20
	maxItems      = 1000
	maxSource     = 128 << 20
)

const skillFile = "SKILL.md"

// skillName is what a skill's directory may be called for every agent.
var skillName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// checkURL refuses an address git would take for something other than a
// repository of a forge, and one with a credential in it: git signs in as
// the machine does, and uniflow keeps no token for it.
func checkURL(address string) error {
	if scheme, _, ok := strings.Cut(address, "://"); ok {
		if !slices.Contains([]string{"https", "http", "ssh"}, scheme) {
			return fmt.Errorf("%s:// is not an address of a repository uniflow reads: %w", scheme, core.ErrInvalid)
		}
		u, err := url.Parse(address)
		if err != nil {
			// Not err itself: it quotes the address, credential and all.
			return fmt.Errorf("the repository's address does not read as a URL: %w", core.ErrInvalid)
		}
		if _, password := u.User.Password(); password || u.User != nil && scheme != "ssh" {
			return fmt.Errorf("leave the credential out of the address: git uses the sign-in of the machine uniflow runs on: %w", core.ErrInvalid)
		}
		if u.Host == "" || strings.HasPrefix(u.Host, "-") {
			return fmt.Errorf("the repository's address names no host: %w", core.ErrInvalid)
		}
		return nil
	}
	// git@host:owner/repo.git
	if !scpLike.MatchString(address) {
		return fmt.Errorf("%q is not a repository's address, such as https://github.com/owner/repo: %w", address, core.ErrInvalid)
	}
	return nil
}

var scpLike = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*@[A-Za-z0-9][A-Za-z0-9.-]*:[^:].*$`)

// forgePage splits a forge's page of a directory or file - GitHub's
// https://github.com/OWNER/REPO/tree/REF/DIR, GitLab's
// https://HOST/GROUP/REPO/-/tree/REF/DIR - into the repository and what
// follows tree/ or blob/.
func forgePage(address string) (repo string, rest []string, file, ok bool) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" {
		return "", nil, false, false
	}
	p := strings.Trim(u.Path, "/")
	for _, sep := range []string{"/-/tree/", "/-/blob/", "/tree/", "/blob/"} {
		before, after, found := strings.Cut(p, sep)
		if found && before != "" && after != "" {
			u.Path, u.RawPath, u.RawQuery, u.Fragment = "/"+before, "", "", ""
			return u.String(), strings.Split(after, "/"), strings.HasSuffix(sep, "blob/"), true
		}
	}
	return "", nil, false, false
}

// splitRef takes the longest leading parts that name a ref as the ref,
// since one may hold slashes, else the first part.
func splitRef(parts []string, refs map[string]string) (ref, dir string) {
	n := 1
	for i := len(parts); i > 1; i-- {
		if _, ok := refs[strings.Join(parts[:i], "/")]; ok {
			n = i
			break
		}
	}
	return strings.Join(parts[:n], "/"), strings.Join(parts[n:], "/")
}

// cleanDir is a directory within a repository, "" its root.
func cleanDir(dir string) (string, error) {
	dir = path.Clean(strings.Trim(strings.TrimSpace(dir), "/"))
	if dir == "." {
		return "", nil
	}
	if dir == ".." || strings.HasPrefix(dir, "../") {
		return "", fmt.Errorf("directory %q is outside of the repository: %w", dir, core.ErrInvalid)
	}
	return dir, nil
}

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// commitOf is the commit a ref stands for now.
func commitOf(refs map[string]string, ref string) (string, error) {
	if c, ok := refs[ref]; ok {
		return c, nil
	}
	if fullCommit.MatchString(ref) {
		return ref, nil
	}
	if ref == "" {
		return "", fmt.Errorf("the repository is empty: %w", core.ErrInvalid)
	}
	return "", fmt.Errorf("the repository has no branch or tag %q: %w", ref, core.ErrInvalid)
}

// repoName is what a repository is called: the last part of its address.
func repoName(address string) string {
	return strings.TrimSuffix(path.Base(strings.ReplaceAll(strings.TrimRight(address, "/"), ":", "/")), ".git")
}

// read finds a source's skills or documents in a tree, and says what it
// left out.
func read(ctx context.Context, t Tree, s Source) (found []Content, skipped []string, err error) {
	in := []Entry{}
	for _, e := range t.Entries() {
		if s.Dir != "" && e.Path != s.Dir && !strings.HasPrefix(e.Path, s.Dir+"/") || slices.Contains(strings.Split(e.Path, "/"), "node_modules") {
			continue
		}
		in = append(in, e)
	}
	if len(in) == 0 && s.Dir != "" {
		return nil, nil, fmt.Errorf("the repository has no %s: %w", s.Dir, core.ErrInvalid)
	}
	var picked []pick
	if s.Kind == Skill {
		picked, skipped = pickSkills(in, s)
	} else {
		picked, skipped = pickDocs(in, s)
	}
	if len(picked) > maxItems {
		return nil, nil, fmt.Errorf("it has %d of them, more than %d: name a directory: %w", len(picked), maxItems, core.ErrInvalid)
	}
	var total int64
	paths := []string{}
	for _, p := range picked {
		for _, e := range p.entries {
			total += e.Size
			paths = append(paths, e.Path)
		}
	}
	if total > maxSource {
		return nil, nil, fmt.Errorf("it has %d MiB of them, more than %d: name a directory: %w", total>>20, maxSource>>20, core.ErrInvalid)
	}
	data, err := t.Read(ctx, paths)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range picked {
		c := Content{Path: p.path, Name: p.name}
		for _, e := range p.entries {
			c.Files = append(c.Files, File{Path: strings.TrimPrefix(e.Path, p.strip), Data: data[e.Path], Executable: e.Executable})
		}
		main := c.Files[0].Data
		if s.Kind == Skill {
			main = data[p.strip+skillFile]
		}
		c.Description = describe(main)
		if s.Kind == Doc {
			c.Links = linked(p.path, main)
		}
		found = append(found, c)
	}
	return found, skipped, nil
}

// pick is an item found in a tree: its files, and what to strip of their
// paths.
type pick struct {
	path, name, strip string
	entries           []Entry
}

// pickSkills finds each directory with a SKILL.md, not looked into for
// further ones.
func pickSkills(in []Entry, s Source) (picked []pick, skipped []string) {
	dirs := []string{}
	for _, e := range in {
		if path.Base(e.Path) == skillFile {
			dirs = append(dirs, path.Dir(e.Path))
		}
	}
	slices.Sort(dirs)
	at := map[string]int{}
	for _, d := range dirs {
		if _, in := within(at, path.Dir(d)); in && d != "." {
			continue
		}
		name, strip := path.Base(d), d+"/"
		if d == "." {
			name, strip = repoName(s.URL), ""
		}
		at[d] = len(picked)
		picked = append(picked, pick{path: d, name: name, strip: strip})
	}
	for _, e := range in {
		if i, ok := within(at, path.Dir(e.Path)); ok {
			picked[i].entries = append(picked[i].entries, e)
		}
	}
	return slices.DeleteFunc(picked, func(p pick) bool {
		why := ""
		switch {
		case !skillName.MatchString(p.name):
			why = "its name is not one agents take"
		case len(p.entries) > maxSkillFiles:
			why = fmt.Sprintf("it has %d files, more than %d", len(p.entries), maxSkillFiles)
		case size(p.entries) > maxSkillSize:
			why = fmt.Sprintf("it has %d MiB, more than %d", size(p.entries)>>20, maxSkillSize>>20)
		default:
			return false
		}
		skipped = append(skipped, p.path+": "+why)
		return true
	}), skipped
}

// within finds the directory of at that dir is, or is in.
func within(at map[string]int, dir string) (int, bool) {
	for {
		if i, ok := at[dir]; ok {
			return i, true
		}
		if dir == "." || dir == "/" {
			return 0, false
		}
		dir = path.Dir(dir)
	}
}

func size(es []Entry) int64 {
	var n int64
	for _, e := range es {
		n += e.Size
	}
	return n
}

func pickDocs(in []Entry, s Source) (picked []pick, skipped []string) {
	for _, e := range in {
		if !markdown(e.Path) {
			continue
		}
		if e.Size > maxDocSize {
			skipped = append(skipped, fmt.Sprintf("%s: it has %d KiB, more than %d", e.Path, e.Size>>10, maxDocSize>>10))
			continue
		}
		name := e.Path
		switch s.Dir {
		case "":
		case e.Path: // the one document asked for
			name = path.Base(e.Path)
		default:
			name = strings.TrimPrefix(e.Path, s.Dir+"/")
		}
		picked = append(picked, pick{path: e.Path, name: name, strip: strings.TrimSuffix(e.Path, name), entries: []Entry{e}})
	}
	return picked, skipped
}

type frontMatter struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// front reads a markdown file's front matter, and what follows it.
func front(data []byte) (m frontMatter, body []byte, err error) {
	text := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(text, []byte("---\n"))
	if !ok {
		return m, text, nil
	}
	head, body, ok := bytes.Cut(rest, []byte("\n---"))
	if !ok {
		return m, text, errors.New("its front matter does not end")
	}
	return m, body, yaml.Unmarshal(head, &m)
}

// describe says in one line what a markdown file is about: its front
// matter's description, else its first heading.
func describe(data []byte) string {
	m, body, _ := front(data)
	d := m.Description
	if d == "" {
		for l := range strings.Lines(string(body)) {
			if h, ok := strings.CutPrefix(strings.TrimSpace(l), "# "); ok {
				d = h
				break
			}
		}
	}
	d = strings.Join(strings.Fields(strings.ToValidUTF8(strings.ReplaceAll(d, "\x00", ""), "")), " ")
	if utf8.RuneCountInString(d) > 1024 {
		d = string([]rune(d)[:1023]) + "…"
	}
	return d
}

// written is an item written in uniflow: a skill's SKILL.md, whose front
// matter names it, or a document by its name.
func written(kind Kind, name, text string) (Content, error) {
	if strings.TrimSpace(text) == "" {
		return Content{}, fmt.Errorf("it has no text: %w", core.ErrInvalid)
	}
	if len(text) > maxDocSize || !utf8.ValidString(text) {
		return Content{}, fmt.Errorf("it is not text of at most %d KiB: %w", maxDocSize>>10, core.ErrInvalid)
	}
	if kind == Skill {
		m, _, err := front([]byte(text))
		if err != nil {
			return Content{}, fmt.Errorf("the skill's front matter: %w: %w", err, core.ErrInvalid)
		}
		if !skillName.MatchString(m.Name) || strings.TrimSpace(m.Description) == "" {
			return Content{}, fmt.Errorf("a skill's front matter says its name (letters, digits and dashes) and its description, by which agents know when to use it: %w", core.ErrInvalid)
		}
		return Content{Name: m.Name, Description: describe([]byte(text)), Files: []File{{Path: skillFile, Data: []byte(text)}}}, nil
	}
	name = strings.TrimSpace(name)
	if name != "" && path.Ext(name) == "" {
		name += ".md"
	}
	if !skillName.MatchString(name) || path.Ext(name) != ".md" {
		return Content{}, fmt.Errorf("document name %q: letters, digits, dots and dashes, such as conventions.md: %w", name, core.ErrInvalid)
	}
	return Content{Name: name, Description: describe([]byte(text)), Links: named(text), Files: []File{{Path: name, Data: []byte(text)}}}, nil
}
