package render

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderMermaidPostsTheSourceAndReturnsThePNG(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.URL.Path + " " + string(b)
		_, _ = w.Write([]byte("PNG"))
	}))
	defer srv.Close()

	png, err := NewKroki(func() string { return srv.URL }).RenderMermaid(context.Background(), "graph TD; A-->B")

	if err != nil || string(png) != "PNG" || got != "/mermaid/png graph TD; A-->B" {
		t.Fatalf("png=%q err=%v request=%q", png, err, got)
	}
}

func TestRenderMermaidReportsKrokisError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Syntax error in graph", http.StatusBadRequest)
	}))
	defer srv.Close()

	_, err := NewKroki(func() string { return srv.URL }).RenderMermaid(context.Background(), "nonsense")

	if err == nil || !strings.Contains(err.Error(), "Syntax error") {
		t.Fatalf("err = %v", err)
	}
}
