package render

import (
	"bytes"
	"context"
	"image"
	"image/png"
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

func TestADiagramIsOnWhite(t *testing.T) {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 10, 4)))

	img, err := png.Decode(bytes.NewReader(onWhite(b.Bytes())))

	if err != nil || img.Bounds().Dx() != 58 || img.Bounds().Dy() != 52 {
		t.Fatalf("%v, %v", img.Bounds(), err)
	}
	if r, _, _, a := img.At(29, 26).RGBA(); r != 0xffff || a != 0xffff {
		t.Fatalf("the middle is %v", img.At(29, 26))
	}
}
