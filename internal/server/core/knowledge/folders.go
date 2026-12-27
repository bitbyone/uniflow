package knowledge

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// maxFolders bounds how many folders a look at a repository tells of, and
// maxAstray how many links out of each.
const (
	maxFolders = 500
	maxAstray  = 20
)

// Folder is one of a repository with documents in it.
type Folder struct {
	Dir  string `json:"dir"`
	Docs int    `json:"docs"`
	// Out are links from its documents to others outside of it, of which
	// OutCount is how many there are.
	Out      []Stray `json:"out"`
	OutCount int     `json:"out_count"`
}

// Stray is a link out of a folder.
type Stray struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Look is what a repository has to choose a folder of.
type Look struct {
	URL     string   `json:"url"`
	Ref     string   `json:"ref"`
	Dir     string   `json:"dir"`
	Folders []Folder `json:"folders"`
	// Unread is a repository too large to say where its links lead.
	Unread bool `json:"unread"`
}

// Look finds the folders of documents in a repository, and which links
// lead out of each, before one is added.
func (s *Service) Look(ctx context.Context, url, ref string) (Look, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	src, err := s.locate(ctx, Source{Kind: Doc, URL: strings.TrimSpace(url), Ref: strings.TrimSpace(ref)})
	if err != nil {
		return Look{}, err
	}
	t, err := s.repos.Open(ctx, src.URL, src.Commit)
	if err != nil {
		return Look{}, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	defer t.Close()
	out := Look{URL: src.URL, Ref: src.Ref, Dir: src.Dir}
	docs := map[string]bool{}
	paths := []string{}
	var total int64
	for _, e := range t.Entries() {
		if markdown(e.Path) && e.Size <= maxDocSize && !slices.Contains(strings.Split(e.Path, "/"), "node_modules") {
			docs[e.Path] = true
			paths = append(paths, e.Path)
			total += e.Size
		}
	}
	links := map[string][]string{}
	if out.Unread = len(paths) > maxItems || total > maxSource; !out.Unread {
		data, err := t.Read(ctx, paths)
		if err != nil {
			return Look{}, err
		}
		for _, p := range paths {
			links[p] = slices.DeleteFunc(linked(p, data[p]), func(to string) bool { return !docs[to] })
		}
	}
	out.Folders = folders(paths, links)
	return out, nil
}

func folders(paths []string, links map[string][]string) []Folder {
	at := map[string]*Folder{}
	for _, p := range paths {
		for dir := path.Dir(p); ; dir = path.Dir(dir) {
			name := dir
			if dir == "." {
				name = ""
			}
			f := at[name]
			if f == nil {
				f = &Folder{Dir: name, Out: []Stray{}}
				at[name] = f
			}
			f.Docs++
			for _, to := range links[p] {
				if name == "" || strings.HasPrefix(to, name+"/") {
					continue
				}
				if f.OutCount++; len(f.Out) < maxAstray {
					f.Out = append(f.Out, Stray{From: strings.TrimPrefix(p, name+"/"), To: to})
				}
			}
			if name == "" {
				break
			}
		}
	}
	out := []Folder{}
	for _, f := range at {
		out = append(out, *f)
	}
	slices.SortFunc(out, func(a, b Folder) int { return cmp.Compare(a.Dir, b.Dir) })
	return out[:min(len(out), maxFolders)]
}
