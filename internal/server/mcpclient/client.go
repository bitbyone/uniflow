// Package mcpclient speaks to remote MCP servers: it lists and calls their
// tools, signs in to them, and searches the public registry for them.
package mcpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

const (
	// maxAnswer bounds what a server may answer to one request.
	maxAnswer = 32 << 20
	// maxTools bounds the tools a server may have.
	maxTools = 500
)

// Client implements mcps.Client.
type Client struct {
	Version string
	// Registry is the public registry; the official one by default.
	Registry string
}

// signed adds what signs a request in to the requests to one origin, and
// notes when the server refuses it.
type signed struct {
	origin        *url.URL
	header, value string
	refused       atomic.Bool
}

func (t *signed) RoundTrip(r *http.Request) (*http.Response, error) {
	if t.value != "" && r.URL.Scheme == t.origin.Scheme && r.URL.Host == t.origin.Host {
		r = r.Clone(r.Context())
		r.Header.Set(t.header, t.value)
	}
	res, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusUnauthorized {
		t.refused.Store(true)
	}
	res.Body = http.MaxBytesReader(nil, res.Body, maxAnswer)
	return res, nil
}

// session connects to a server for the time of f. A server's refusal of
// the sign-in comes back as mcps.ErrSignIn.
func (c Client) session(ctx context.Context, a mcps.Access, f func(cs *mcp.ClientSession) error) error {
	u, err := url.Parse(a.URL)
	if err != nil {
		return err
	}
	t := &signed{origin: u}
	switch a.Auth {
	case mcps.Header:
		t.header, t.value = a.Header, a.Secret
	case mcps.OAuth:
		k, err := parseKept(a.Secret)
		if err != nil {
			return err
		}
		t.header, t.value = "Authorization", "Bearer "+k.Token.AccessToken
	}
	cs, err := c.mcp().Connect(ctx, &mcp.StreamableClientTransport{Endpoint: a.URL, HTTPClient: &http.Client{Transport: t}, DisableStandaloneSSE: true}, nil)
	if err == nil {
		err = f(cs)
		_ = cs.Close()
	}
	if err != nil && t.refused.Load() {
		return mcps.ErrSignIn
	}
	return err
}

// mcp is a client that offers servers nothing of its own: they may not ask
// it for a model's answer or the person's.
func (c Client) mcp() *mcp.Client {
	return mcp.NewClient(&mcp.Implementation{Name: "uniflow", Version: c.Version}, &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{}})
}

func (c Client) Tools(ctx context.Context, a mcps.Access) ([]mcps.Offer, error) {
	var out []mcps.Offer
	err := c.session(ctx, a, func(cs *mcp.ClientSession) error {
		for t, err := range cs.Tools(ctx, nil) {
			if err != nil {
				return err
			}
			if len(out) == maxTools {
				return fmt.Errorf("the server has more than %d tools", maxTools)
			}
			schema, err := json.Marshal(t.InputSchema)
			if err != nil {
				return fmt.Errorf("tool %s: %w", t.Name, err)
			}
			o := mcps.Offer{Name: t.Name, Title: t.Title, Description: t.Description, InputSchema: schema}
			if t.Annotations != nil {
				o.ReadOnly = t.Annotations.ReadOnlyHint
				if o.Title == "" {
					o.Title = t.Annotations.Title
				}
			}
			out = append(out, o)
		}
		return nil
	})
	return out, err
}

func (c Client) Call(ctx context.Context, a mcps.Access, tool string, args json.RawMessage) (mcps.Result, error) {
	var res *mcp.CallToolResult
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	err := c.session(ctx, a, func(cs *mcp.ClientSession) (err error) {
		res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		return err
	})
	if err != nil {
		return mcps.Result{}, err
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return mcps.Result{}, fmt.Errorf("tool %s: %w", tool, err)
	}
	var text []string
	for _, c := range res.Content {
		switch v := c.(type) {
		case *mcp.TextContent:
			text = append(text, v.Text)
		default:
			text = append(text, fmt.Sprintf("[%s]", strings.TrimSuffix(strings.TrimPrefix(fmt.Sprintf("%T", c), "*mcp."), "Content")))
		}
	}
	return mcps.Result{Raw: raw, Text: strings.Join(text, "\n"), Failed: res.IsError}, nil
}
