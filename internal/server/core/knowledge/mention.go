package knowledge

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// A text names a skill or a document by `@name`, and what is in a folder of
// documents by `@name/its/path.md` (ADR 0030). An agent is told where that
// is; naming gives it nothing.

// mention takes no letter before its @, so an address of mail is none.
var mention = regexp.MustCompile(`(^|[^\p{L}\p{N}_@/.])@([\p{L}\p{N}][\p{L}\p{N}_.-]*(?:/[\p{L}\p{N}_.-]+)*/?)`)

// mentions calls f with each of a text, without its @ and the stop or dash
// after it, and puts what f says in its place.
func mentions(text string, f func(name string) (string, bool)) string {
	var b strings.Builder
	end := 0
	for _, m := range mention.FindAllStringSubmatchIndex(text, -1) {
		name := strings.TrimRight(text[m[4]:m[5]], ".-/")
		if said, ok := f(name); ok {
			b.WriteString(text[end : m[4]-1])
			b.WriteString(said)
			end = m[4] + len(name)
		}
	}
	return b.String() + text[end:]
}

// thing is what a mention or a link stands for: an item, or a folder of a
// source's documents. Gone is one in a folder there is, which has no such
// file.
type thing struct {
	item   Item
	source Source
	// sub is a folder within the source.
	sub  string
	gone bool
}

// mentioned finds what a text of a project, or of the company with 0,
// names. The project's own comes before the company's.
func (r Registry) mentioned(name string, project int64) (thing, bool) {
	for _, at := range slices.Compact([]int64{project, 0}) {
		head, rest, _ := strings.Cut(name, "/")
		for _, s := range r.Sources {
			if s.Kind != Doc || s.Name != head || s.ProjectID != at {
				continue
			}
			if rest == "" {
				return thing{source: s}, true
			}
			for _, i := range r.Items {
				if i.SourceID == s.ID && i.Name == rest {
					return thing{source: s, item: i}, true
				}
			}
			folder := slices.ContainsFunc(r.Items, func(i Item) bool { return i.SourceID == s.ID && strings.HasPrefix(i.Name, rest+"/") })
			return thing{source: s, sub: rest, gone: !folder}, true
		}
		for _, i := range r.Items {
			if i.ProjectID == at && (i.Kind == Skill && i.Name == name || i.Kind == Doc && i.SourceID == 0 && (i.Name == name || i.Name == name+".md")) {
				return thing{item: i}, true
			}
		}
	}
	return thing{}, false
}

// had is where a run has things: the paths of what it is given.
type had struct {
	reg   Registry
	roots map[int64]string
	paths map[string]bool
}

func newHad(r Registry, given []Given) had {
	h := had{reg: r, roots: docRoots(r.Sources), paths: map[string]bool{}}
	for _, g := range given {
		h.paths[g.Path] = true
	}
	return h
}

// at is what to call a thing in a prompt, and whether the run has it: a
// folder only when it has all of it.
func (h had) at(t thing) (string, bool) {
	switch {
	case t.gone:
		return "", false
	case t.item.ID != 0 && t.item.Kind == Skill:
		return t.item.Name, h.paths[path.Join(skillsDir("claude"), t.item.Name)] || h.paths[path.Join(skillsDir(""), t.item.Name)]
	case t.item.ID != 0:
		p := docPath(h.roots, t.item)
		return p, h.paths[p]
	}
	any := false
	for _, i := range h.reg.Items {
		if i.SourceID != t.source.ID || t.sub != "" && !strings.HasPrefix(i.Name, t.sub+"/") {
			continue
		}
		if !h.paths[docPath(h.roots, i)] {
			return "", false
		}
		any = true
	}
	return folderPath(h.roots, t.source, t.sub), any
}

// fill puts where things are in place of what names them.
func (h had) fill(text string, project int64) string {
	return mentions(text, func(name string) (string, bool) {
		t, ok := h.reg.mentioned(name, project)
		if !ok {
			return "", false
		}
		if at, ok := h.at(t); ok {
			return at, true
		}
		return name + " (not available)", true
	})
}

// Link is a mention or a link that leads to what a persona does not get.
type Link struct {
	// Block is the text that says it, or the block that gives the document
	// which does; From is the document's name then.
	Block int64  `json:"block"`
	From  string `json:"from"`
	// Text is the mention or the link as it is written.
	Text string `json:"text"`
	// ItemID is the skill or document it leads to, and SourceID its folder,
	// or the folder alone. Name and Folder are what they are called.
	ItemID   int64  `json:"item_id"`
	SourceID int64  `json:"source_id"`
	Kind     Kind   `json:"kind"`
	Name     string `json:"name"`
	Folder   string `json:"folder"`
	// Gone is one that leads to nothing uniflow has.
	Gone bool `json:"gone"`
}

func (h had) missing(name string, project int64) (Link, bool) {
	t, ok := h.reg.mentioned(name, project)
	if !ok {
		return Link{}, false
	}
	if _, ok := h.at(t); ok {
		return Link{}, false
	}
	l := lead(t)
	l.Text = "@" + name
	return l, true
}

func lead(t thing) Link {
	l := Link{ItemID: t.item.ID, SourceID: t.source.ID, Kind: Doc, Name: t.item.Name, Gone: t.gone}
	if t.item.ID != 0 {
		l.Kind = t.item.Kind
	}
	if l.Kind == Doc {
		l.Folder = t.source.Name
	}
	return l
}

// Text is a block that says something, of a project or the company.
type Text struct {
	Block     int64
	ProjectID int64
	Text      string
}

// Fill puts where the persona has things in place of what names them.
func (b Brief) Fill(text string, project int64) string { return b.had.fill(text, project) }

// Missing are the mentions of these texts, and the links of the documents
// it gets, that lead to what the persona does not get in a project.
func (b Brief) Missing(texts []Text, project int64) []Link {
	out := []Link{}
	add := func(l Link, block int64, from string) {
		l.Block, l.From = block, from
		if !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	for _, t := range texts {
		mentions(t.Text, func(name string) (string, bool) {
			if l, ok := b.had.missing(name, t.ProjectID); ok {
				add(l, t.Block, "")
			}
			return "", false
		})
	}
	for _, c := range b.Choices {
		if c.InsteadOf != 0 || c.Kind != Doc {
			continue
		}
		i := b.had.item(c.ItemID)
		for _, to := range i.Links {
			if name, ok := strings.CutPrefix(to, "@"); ok {
				if l, ok := b.had.missing(name, i.ProjectID); ok {
					add(l, c.Blocks[0], i.Name)
				}
			} else if l, ok := b.had.astray(i, to, project); ok {
				add(l, c.Blocks[0], i.Name)
			}
		}
	}
	return out
}

func (h had) item(id int64) Item {
	for _, i := range h.reg.Items {
		if i.ID == id {
			return i
		}
	}
	return Item{}
}

func (h had) source(id int64) Source {
	for _, s := range h.reg.Sources {
		if s.ID == id {
			return s
		}
	}
	return Source{}
}

// astray is the link of a document to another file of its repository,
// when the run does not have that.
func (h had) astray(i Item, to string, project int64) (Link, bool) {
	root := h.roots[i.SourceID]
	if h.paths[path.Join(root, to)] {
		return Link{}, false
	}
	l := Link{Kind: Doc, Name: to, Gone: true}
	for _, o := range h.reg.Items {
		if o.Kind == Doc && o.SourceID != 0 && o.Path == to && h.roots[o.SourceID] == root && (o.ProjectID == 0 || o.ProjectID == project) {
			l = lead(thing{item: o, source: h.source(o.SourceID)})
			if o.SourceID == i.SourceID {
				break
			}
		}
	}
	l.Text = to
	return l, true
}

var (
	mdLink = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)>?(?:\s+["'(][^)]*)?\)`)
	mdRef  = regexp.MustCompile(`(?m)^\s{0,3}\[[^\]]+\]:\s*<?([^\s>]+)`)
	fenced = regexp.MustCompile("(?ms)^\\s*(```|~~~).*?^\\s*(```|~~~)\\s*$")
)

// linked are the markdown files of its repository a document links to, by
// their paths there.
func linked(at string, text []byte) []string {
	text = fenced.ReplaceAll(text, nil)
	var out []string
	for _, re := range []*regexp.Regexp{mdLink, mdRef} {
		for _, m := range re.FindAllSubmatch(text, -1) {
			u, err := url.Parse(string(m[1]))
			if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || strings.HasPrefix(u.Path, "/") || !markdown(u.Path) {
				continue
			}
			to := path.Join(path.Dir(at), u.Path)
			if to != ".." && !strings.HasPrefix(to, "../") && !slices.Contains(out, to) {
				out = append(out, to)
			}
		}
	}
	return out
}

// named are the mentions of a document written in uniflow, an @ first.
func named(text string) []string {
	var out []string
	mentions(text, func(name string) (string, bool) {
		if !slices.Contains(out, "@"+name) {
			out = append(out, "@"+name)
		}
		return "", false
	})
	return out
}

func markdown(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return ext == ".md" || ext == ".markdown"
}

// Rename is a text with a thing's new name in the mentions of its old
// one, and whether there were any.
func Rename(text, was, now string) (string, bool) {
	changed := false
	short := func(s string) string { return strings.TrimSuffix(s, ".md") }
	text = mentions(text, func(name string) (string, bool) {
		head, rest, in := strings.Cut(name, "/")
		if head != was && head != short(was) {
			return "", false
		}
		changed = true
		if in {
			return "@" + now + "/" + rest, true
		}
		return "@" + now, true
	})
	return text, changed
}
