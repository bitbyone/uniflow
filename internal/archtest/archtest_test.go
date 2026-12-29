// Package archtest checks the import rules of docs/architecture.md (rules
// 1–3). When a rule here changes, that document changes with it.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const module = "github.com/bitbyone/uniflow/"

// sliceRank orders the domain slices: a slice may import only slices of a
// lower rank.
var sliceRank = map[string]int{
	"config":    0,
	"projects":  0,
	"fleet":     0,
	"knowledge": 0,
	"mcps":      0,
	"blocks":    1,
	"threads":   2,
	"plans":     3,
	"runs":      4,
}

const (
	core     = "internal/server/core"
	app      = "internal/server/app"
	server   = "internal/server/"
	worker   = "internal/worker/"
	protocol = "internal/protocol"
	memstore = "internal/server/store/memstore"
)

type importRef struct {
	path string
	test bool // imported by a _test.go file
}

func TestImportRules(t *testing.T) {
	root := repoRoot(t)
	for pkg, imports := range packages(t, root) {
		for _, imp := range imports {
			if imp.test && imp.path == memstore {
				continue // tests of any package may run on the in-memory store
			}
			if err := check(pkg, imp.path); err != "" {
				t.Errorf("%s imports %s: %s", pkg, imp.path, err)
			}
		}
	}
}

// check returns why pkg may not import imp, or "".
func check(pkg, imp string) string {
	switch {
	case strings.HasPrefix(pkg, protocol):
		return "protocol imports nothing of uniflow (rule 1)"
	case strings.HasPrefix(pkg, server) && strings.HasPrefix(imp, worker),
		strings.HasPrefix(pkg, worker) && strings.HasPrefix(imp, server):
		return "server and worker meet only in internal/protocol (rule 1)"
	}
	if strings.HasPrefix(pkg, core) {
		if !strings.HasPrefix(imp, core) && !strings.HasPrefix(imp, protocol) {
			return "the domain never imports an adapter (rule 2)"
		}
		from, to := slice(pkg), slice(imp)
		if from == "" || to == "" || from == to {
			return ""
		}
		fr, ok1 := sliceRank[from]
		tr, ok2 := sliceRank[to]
		switch {
		case !ok1 || !ok2:
			return "unknown slice; add it to architecture.md and sliceRank"
		case tr >= fr:
			return "slices import only lower slices; use a hook interface (rule 3)"
		}
		return ""
	}
	if a := adapter(pkg); a != "" {
		if b := adapter(imp); b != "" && b != a {
			return "adapters never import each other; wire them in app (rule 2)"
		}
	}
	return ""
}

// slice names the domain slice a core package belongs to; "" is the kernel.
func slice(pkg string) string {
	rest, ok := strings.CutPrefix(pkg, core+"/")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

// adapter names the server adapter a package belongs to, if it is one.
func adapter(pkg string) string {
	rest, ok := strings.CutPrefix(pkg, server)
	if !ok || strings.HasPrefix(pkg, core) || strings.HasPrefix(pkg, app) {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

// packages maps each uniflow package directory (relative to the root) to
// the uniflow packages it imports, tests included.
func packages(t *testing.T, root string) map[string][]importRef {
	t.Helper()
	out := map[string][]importRef{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "dist" || strings.HasPrefix(n, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		rel = filepath.ToSlash(rel)
		for _, s := range f.Imports {
			if imp, ok := strings.CutPrefix(strings.Trim(s.Path.Value, `"`), module); ok {
				out[rel] = append(out[rel], importRef{imp, strings.HasSuffix(path, "_test.go")})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		pkg, imp string
		ok       bool
	}{
		{"internal/server/core/runs", "internal/server/core/threads", true},
		{"internal/server/core/threads", "internal/server/core/runs", false},
		{"internal/server/core/threads", "internal/server/core", true},
		{"internal/server/core/projects", "internal/server/core/fleet", false},
		{"internal/server/core/runs", "internal/protocol", true},
		{"internal/server/core/runs", "internal/server/store", false},
		{"internal/server/store", "internal/server/core/runs", true},
		{"internal/server/api", "internal/server/bus", false},
		{"internal/server/app", "internal/server/bus", true},
		{"internal/server/hub", "internal/worker/bridge", false},
		{"internal/worker/bridge", "internal/protocol", true},
		{"internal/worker/bridge", "internal/server/core", false},
		{"internal/protocol", "internal/server/core", false},
		{"internal/server/core/orchestrator", "internal/server/core/threads", false},
	}
	for _, c := range cases {
		if got := check(c.pkg, c.imp) == ""; got != c.ok {
			t.Errorf("check(%s, %s) allowed=%v, want %v", c.pkg, c.imp, got, c.ok)
		}
	}
}
