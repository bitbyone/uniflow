package mcpclient

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

const officialRegistry = "https://registry.modelcontextprotocol.io"

// Search looks for remote servers in the public registry.
func (c Client) Search(ctx context.Context, query string) ([]mcps.Found, error) {
	q := url.Values{"search": {query}, "limit": {"100"}, "version": {"latest"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cmp.Or(c.Registry, officialRegistry)+"/v0/servers?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("the MCP registry: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the MCP registry says %s", res.Status)
	}
	var page struct {
		Servers []struct {
			Server struct {
				Name, Title, Description, WebsiteURL string
				Remotes                              []struct {
					Type, URL string
					Headers   []struct {
						Name, Value string
						IsRequired  bool
						IsSecret    bool
					}
				}
			}
			Meta map[string]struct{ Status string } `json:"_meta"`
		}
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, maxAnswer)).Decode(&page); err != nil {
		return nil, fmt.Errorf("the MCP registry: %w", err)
	}
	out := []mcps.Found{}
	seen := map[string]bool{}
	for _, e := range page.Servers {
		if s := e.Meta["io.modelcontextprotocol.registry/official"].Status; s != "" && s != "active" {
			continue
		}
		for _, r := range e.Server.Remotes {
			if r.Type != "streamable-http" || strings.Contains(r.URL, "{") || seen[r.URL] {
				continue // {} is an address that has to be made up first
			}
			seen[r.URL] = true
			f := mcps.Found{Name: e.Server.Name, Title: cmp.Or(e.Server.Title, e.Server.Name), Description: e.Server.Description, Website: e.Server.WebsiteURL, URL: r.URL}
			for _, h := range r.Headers {
				if h.IsSecret || h.IsRequired && f.Header == "" {
					f.Header = h.Name
					f.Prefix = ""
					if before, _, ok := strings.Cut(h.Value, "{"); ok {
						f.Prefix = before
					}
				}
			}
			out = append(out, f)
		}
	}
	query = strings.ToLower(query)
	slices.SortStableFunc(out, func(a, b mcps.Found) int { return cmp.Compare(rank(a, query), rank(b, query)) })
	return out, nil
}

// rank puts a server published by who it is named after first:
// app.linear/linear before those that speak to it for them.
func rank(f mcps.Found, query string) int {
	owner, name, _ := strings.Cut(strings.ToLower(f.Name), "/")
	n := 0
	if !slices.Contains(strings.Split(owner, "."), query) {
		n += 2
	}
	if name != query {
		n++
	}
	return n
}
