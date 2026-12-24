package bridge

import (
	"archive/tar"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
)

func TestARunsFilesComeFromTheControlPlane(t *testing.T) {
	b := fileServer(t, tar.Header{Name: ".claude/skills/a/run.sh", Mode: 0o755, Typeflag: tar.TypeReg})

	dir, err := b.fetchFiles(context.Background(), protocol.RunSpec{RunID: 7, Files: true})
	if err != nil {
		t.Fatal(err)
	}

	name := filepath.Join(dir, ".claude/skills/a/run.sh")
	got, err := os.ReadFile(name)
	if err != nil || string(got) != "text" {
		t.Fatalf("%q, %v", got, err)
	}
	if st, _ := os.Stat(name); st.Mode()&0o100 == 0 {
		t.Fatalf("mode %s", st.Mode())
	}
	if dir, err := b.fetchFiles(context.Background(), protocol.RunSpec{RunID: 8}); dir != "" || err != nil {
		t.Fatalf("a run without files: %q, %v", dir, err)
	}
}

func TestARunsFilesStayInTheirDirectory(t *testing.T) {
	for _, h := range []tar.Header{
		{Name: "../out", Mode: 0o644, Typeflag: tar.TypeReg},
		{Name: "/tmp/uniflow-out", Mode: 0o644, Typeflag: tar.TypeReg},
		{Name: "link", Linkname: "/etc", Typeflag: tar.TypeSymlink},
	} {
		b := fileServer(t, h)
		if dir, err := b.fetchFiles(context.Background(), protocol.RunSpec{RunID: 7, Files: true}); err == nil {
			t.Errorf("%s written to %s", h.Name, dir)
		}
		if left, _ := os.ReadDir(b.dir); len(left) != 0 {
			t.Errorf("%s left %v", h.Name, left)
		}
	}
}

// fileServer is a bridge to a control plane whose run 7 has one file.
func fileServer(t *testing.T, h tar.Header) *Bridge {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/runs/7/files" || r.Header.Get("Authorization") != "Bearer w1:s" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		tw := tar.NewWriter(w)
		if h.Typeflag == tar.TypeReg {
			h.Size = 4
		}
		_ = tw.WriteHeader(&h)
		if h.Size > 0 {
			_, _ = tw.Write([]byte("text"))
		}
		_ = tw.Close()
	}))
	t.Cleanup(srv.Close)
	return New(Identity{ServerURL: srv.URL + "/", WorkerID: "w1", Secret: "s"}, t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}
