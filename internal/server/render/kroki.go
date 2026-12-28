// Package render turns diagram source into images with Kroki.
package render

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

type Kroki struct {
	// URL gives Kroki's address as the settings say it now; "" is none.
	URL    func() string
	Client *http.Client
}

func NewKroki(url func() string) *Kroki {
	return &Kroki{URL: url, Client: &http.Client{Timeout: 30 * time.Second}}
}

func (k *Kroki) RenderMermaid(ctx context.Context, src string) ([]byte, error) {
	url := strings.TrimRight(k.URL(), "/")
	if url == "" {
		return nil, fmt.Errorf("no Kroki configured; set its address in the web UI's settings")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/mermaid/png", strings.NewReader(src))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/plain")
	res, err := k.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kroki: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return nil, fmt.Errorf("kroki: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kroki: %s: %s", res.Status, strings.TrimSpace(string(body[:min(len(body), 300)])))
	}
	return onWhite(body), nil
}

// onWhite puts a picture on white, with a margin: Mermaid draws dark lines
// on nothing, which are not seen where a dark theme shows them.
func onWhite(b []byte) []byte {
	const margin = 24
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return b
	}
	size := img.Bounds().Size()
	page := image.NewRGBA(image.Rect(0, 0, size.X+2*margin, size.Y+2*margin))
	draw.Draw(page, page.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(page, image.Rect(margin, margin, margin+size.X, margin+size.Y), img, img.Bounds().Min, draw.Over)
	var out bytes.Buffer
	if err := png.Encode(&out, page); err != nil {
		return b
	}
	return out.Bytes()
}
