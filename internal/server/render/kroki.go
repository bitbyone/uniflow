// Package render turns diagram source into images with Kroki.
package render

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Kroki struct {
	URL    string
	Client *http.Client
}

func NewKroki(url string) *Kroki {
	return &Kroki{URL: strings.TrimRight(url, "/"), Client: &http.Client{Timeout: 30 * time.Second}}
}

func (k *Kroki) RenderMermaid(ctx context.Context, src string) ([]byte, error) {
	if k.URL == "" {
		return nil, fmt.Errorf("no Kroki configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k.URL+"/mermaid/png", strings.NewReader(src))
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
	return body, nil
}
