package knowledge

import (
	"bytes"
	"cmp"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// How something changes with an update.
type How string

const (
	Added   How = "added"
	Changed How = "changed"
	Removed How = "removed"
)

// Change is what an update does to an item.
type Change struct {
	Path  string       `json:"path"`
	Name  string       `json:"name"`
	How   How          `json:"how"`
	Files []FileChange `json:"files"`
}

// FileChange is what an update does to a file.
type FileChange struct {
	Path string `json:"path"`
	How  How    `json:"how"`
	// Diff is the change line by line, each starting with "+", "-" or " ",
	// and "…" where unchanged ones are left out; empty for a file that is
	// not text.
	Diff []string `json:"diff"`
}

func sortedItems(m map[string]Item) []Item {
	return slices.SortedFunc(maps.Values(m), func(a, b Item) int { return cmp.Compare(a.Path, b.Path) })
}

func compare(before, after []File) []FileChange {
	old := map[string]File{}
	for _, f := range before {
		old[f.Path] = f
	}
	out := []FileChange{}
	for _, f := range after {
		o, ok := old[f.Path]
		delete(old, f.Path)
		switch {
		case !ok:
			out = append(out, FileChange{Path: f.Path, How: Added, Diff: diff(nil, f.Data)})
		case !bytes.Equal(o.Data, f.Data) || o.Executable != f.Executable:
			out = append(out, FileChange{Path: f.Path, How: Changed, Diff: diff(o.Data, f.Data)})
		}
	}
	for _, f := range before {
		if _, gone := old[f.Path]; gone {
			out = append(out, FileChange{Path: f.Path, How: Removed, Diff: diff(f.Data, nil)})
		}
	}
	return out
}

// maxCompared bounds comparing lines: past it a changed part shows as
// replaced whole.
const maxCompared = 4_000_000

// diff is a change line by line.
func diff(before, after []byte) []string {
	if !text(before) || !text(after) {
		return []string{}
	}
	a, b := split(before), split(after)
	// What both start and end with does not need comparing.
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	lines := prefixed(" ", a[:head])
	lines = append(lines, middle(a[head:len(a)-tail], b[head:len(b)-tail])...)
	return shorten(append(lines, prefixed(" ", a[len(a)-tail:])...))
}

func text(b []byte) bool { return utf8.Valid(b) && !bytes.Contains(b, []byte{0}) }

func split(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func prefixed(p string, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = p + l
	}
	return out
}

// middle compares lines by their longest common subsequence.
func middle(a, b []string) []string {
	if len(a)*len(b) > maxCompared {
		return append(prefixed("-", a), prefixed("+", b)...)
	}
	w := len(b) + 1
	common := make([]int32, (len(a)+1)*w) // of a[i:] and b[j:]
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				common[i*w+j] = common[(i+1)*w+j+1] + 1
			} else {
				common[i*w+j] = max(common[(i+1)*w+j], common[i*w+j+1])
			}
		}
	}
	out := []string{}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, " "+a[i])
			i, j = i+1, j+1
		case common[(i+1)*w+j] >= common[i*w+j+1]:
			out = append(out, "-"+a[i])
			i++
		default:
			out = append(out, "+"+b[j])
			j++
		}
	}
	return append(append(out, prefixed("-", a[i:])...), prefixed("+", b[j:])...)
}

// shorten leaves three unchanged lines around each change.
func shorten(lines []string) []string {
	const around = 3
	near := make([]bool, len(lines))
	for i, l := range lines {
		if l[0] != ' ' {
			for k := max(0, i-around); k <= min(len(lines)-1, i+around); k++ {
				near[k] = true
			}
		}
	}
	out := []string{}
	for i, l := range lines {
		if near[i] {
			out = append(out, l)
		} else if i == 0 || near[i-1] {
			out = append(out, "…")
		}
	}
	return out
}
