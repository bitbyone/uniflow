package bridge

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnAgentReachesItsRunsMCPServersOnly(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+string(body))
	}))
	t.Cleanup(srv.Close)
	b := New(Identity{ServerURL: srv.URL, WorkerID: "w1", Secret: "s"}, t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	b.tools.Allow("job", 7)
	servers, err := b.proxyMCP()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp/{server}", servers)
	ask := func(path, token string) int {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader("{}"))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}

	if code := ask("/mcp/tracker", "job"); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if code := ask("/mcp/..%2F..%2F8%2Fmcp%2Ftracker", "job"); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if code := ask("/mcp/tracker", "another"); code != http.StatusForbidden {
		t.Fatalf("a token of no run: %d", code)
	}

	if len(got) != 2 || got[0] != "POST /api/runs/7/mcp/tracker Bearer w1:s {}" || !strings.HasPrefix(got[1], "POST /api/runs/7/mcp/") {
		t.Fatalf("the control plane got %q", got)
	}
}
