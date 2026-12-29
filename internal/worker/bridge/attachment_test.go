package bridge

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
)

func TestAnAttachmentIsPutInTheRunsTask(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/runs/7/attachments/12" || r.Header.Get("Authorization") != "Bearer w1:s" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="../my $(page).png"`)
		_, _ = w.Write([]byte("png"))
	}))
	defer srv.Close()
	b := New(Identity{ServerURL: srv.URL, WorkerID: "w1", Secret: "s"}, t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.Machine = func(context.Context) protocol.Machine {
		return protocol.Machine{Envs: []protocol.Env{{Name: "dev", Sandbox: "box"}}}
	}
	b.runs[7] = &run{spec: protocol.RunSpec{RunID: 7, ThreadID: 3, Env: "dev"}}
	wrote := map[string]string{}
	b.Write = func(_ context.Context, sandbox, path string, data []byte) error {
		wrote[sandbox+":"+path] = string(data)
		return nil
	}

	at, err := b.Attachment(context.Background(), 7, 12)

	if err != nil || at != "/work/uf-3-7/attachments/12-my---page-.png" || wrote["box:"+at] != "png" {
		t.Fatalf("at %q, %v, wrote %v", at, err, wrote)
	}
	if _, err := b.Attachment(context.Background(), 7, 13); err == nil || !strings.Contains(err.Error(), "no attachment 13") {
		t.Fatalf("another: %v", err)
	}
}
