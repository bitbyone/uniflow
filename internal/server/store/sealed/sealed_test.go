package sealed_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/store/sealed"
)

func TestASecretIsSealedByAKeyOnlyTheUserCanRead(t *testing.T) {
	dir := t.TempDir()
	box, err := sealed.Load(dir)
	must(t, err)

	v := box.Seal("ghp_secret")

	if strings.Contains(v, "ghp_secret") || v == box.Seal("ghp_secret") {
		t.Fatalf("sealed as %q", v)
	}
	if fi, err := os.Stat(filepath.Join(dir, sealed.KeyFile)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", fi, err)
	}
	again, err := sealed.Load(dir)
	must(t, err)
	if got, err := again.Open(v); err != nil || got != "ghp_secret" {
		t.Fatalf("opened %q, %v", got, err)
	}
	other, err := sealed.New([]byte(strings.Repeat("k", 32)))
	must(t, err)
	if _, err := other.Open(v); err == nil {
		t.Fatal("another key opened it")
	}
	if box.Seal("") != "" {
		t.Fatal("nothing was sealed into something")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
