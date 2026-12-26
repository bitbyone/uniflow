package archtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// spacing finds a gap, a padding or a margin written in pixels.
var spacing = regexp.MustCompile(`(?m)^\s*(?:(?:row-|column-)?gap|(?:margin|padding)[a-z-]*):[^;]*\dpx`)

// TestSpacingIsOfTheScale holds the web UI to the steps of tokens.css
// (docs/guidelines.md, Look): sizes of one's own are how gaps grow uneven.
func TestSpacingIsOfTheScale(t *testing.T) {
	src := filepath.Join(repoRoot(t), "web", "src")
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".svelte") && !strings.HasSuffix(path, "base.css") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range spacing.FindAllString(string(b), -1) {
			t.Errorf("%s has %q; use --wa-space-* or --uf-space-sm", strings.TrimPrefix(path, src+"/"), strings.TrimSpace(m))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
