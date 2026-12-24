package mcpclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/mcpclient"
)

func TestAServerIsListedAndCalledWithItsToken(t *testing.T) {
	srv := httptest.NewServer(guarded("X-Key", func(v string) bool { return v == "k" }, tools()))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	a := mcps.Access{URL: srv.URL, Auth: mcps.Header, Header: "X-Key", Secret: "k"}

	offers, err := mcpclient.Client{}.Tools(ctx, a)
	if err != nil || len(offers) != 1 || offers[0].Name != "echo" || !offers[0].ReadOnly || !strings.Contains(string(offers[0].InputSchema), `"text"`) {
		t.Fatalf("%+v, %v", offers, err)
	}
	res, err := mcpclient.Client{}.Call(ctx, a, "echo", json.RawMessage(`{"text":"hi"}`))
	if err != nil || res.Text != "hi" || res.Failed || !strings.Contains(string(res.Raw), `"hi"`) {
		t.Fatalf("%+v, %v", res, err)
	}
	a.Secret = "wrong"
	if _, err := (mcpclient.Client{}).Tools(ctx, a); !errors.Is(err, mcps.ErrSignIn) {
		t.Fatalf("a wrong token: %v", err)
	}
}

func TestATokenStaysWithItsServer(t *testing.T) {
	var got []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get("X-Key"))
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(other.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)

	if _, err := (mcpclient.Client{}).Tools(context.Background(), mcps.Access{URL: srv.URL, Auth: mcps.Header, Header: "X-Key", Secret: "k"}); err == nil {
		t.Fatal("no error")
	}
	if strings.Join(got, "") != "" {
		t.Fatalf("the token went to another server: %v", got)
	}
}

func TestSigningInAndRenewing(t *testing.T) {
	s := newSignInServer(t)
	ctx := context.Background()
	c := mcpclient.Client{}

	in, err := c.SignIn(ctx, s.URL+"/mcp", "http://uniflow.test/back")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Cancel()
	page, _ := url.Parse(in.URL)
	if q := page.Query(); in.State == "" || q.Get("state") != in.State || q.Get("redirect_uri") != "http://uniflow.test/back" || q.Get("code_challenge") == "" {
		t.Fatalf("page %s", in.URL)
	}
	secret, err := in.Finish(ctx, "the-code", s.URL)
	if err != nil {
		t.Fatal(err)
	}
	a := mcps.Access{URL: s.URL + "/mcp", Auth: mcps.OAuth, Secret: secret}
	if offers, err := c.Tools(ctx, a); err != nil || len(offers) != 1 {
		t.Fatalf("%+v, %v", offers, err)
	}

	// The token has a minute left.
	renewed, err := c.Renew(ctx, secret)
	if err != nil || renewed == secret {
		t.Fatalf("not renewed: %v", err)
	}
	a.Secret = renewed
	if _, err := c.Tools(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Renew(ctx, secret); !errors.Is(err, mcps.ErrSignIn) {
		t.Fatalf("a renewal the server refuses: %v", err)
	}
}

func TestTheRegistryIsSearched(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v0/servers" || r.URL.Query().Get("search") != "linear" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"servers":[
			{"server":{"name":"com.proxy/linear","description":"By others","remotes":[{"type":"streamable-http","url":"https://proxy.com/linear","headers":[{"name":"Authorization","value":"Bearer {key}","isRequired":true,"isSecret":true}]}]}},
			{"server":{"name":"app.linear/linear","title":"Linear","remotes":[{"type":"sse","url":"https://mcp.linear.app/sse"},{"type":"streamable-http","url":"https://mcp.linear.app/mcp"}]}},
			{"server":{"name":"io.x/local","packages":[{}]}},
			{"server":{"name":"io.x/gone","remotes":[{"type":"streamable-http","url":"https://gone"}]},"_meta":{"io.modelcontextprotocol.registry/official":{"status":"deleted"}}}
		]}`)
	}))
	t.Cleanup(srv.Close)

	found, err := mcpclient.Client{Registry: srv.URL}.Search(context.Background(), "linear")

	if err != nil || len(found) != 2 {
		t.Fatalf("%+v, %v", found, err)
	}
	if found[0].URL != "https://mcp.linear.app/mcp" || found[0].Title != "Linear" || found[1].Header != "Authorization" || found[1].Prefix != "Bearer " {
		t.Fatalf("%+v", found)
	}
}

// tools is an MCP server with one tool.
func tools() http.Handler {
	s := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	type args struct {
		Text string `json:"text"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "echo", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(_ context.Context, _ *mcp.CallToolRequest, in args) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: in.Text}}}, nil, nil
	})
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil)
}

func guarded(header string, ok func(string) bool, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ok(r.Header.Get(header)) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// newSignInServer is an MCP server at /mcp that people sign in to. Its
// tokens last a minute, and each renewal is good once.
func newSignInServer(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	n := 0
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	reply := func(w http.ResponseWriter, status int, v map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.Handle("/mcp", guarded("Authorization", func(v string) bool {
		mu.Lock()
		defer mu.Unlock()
		return n > 0 && v == fmt.Sprintf("Bearer access-%d", n)
	}, tools()))
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"resource": srv.URL + "/mcp", "authorization_servers": []string{srv.URL}})
	})
	mux.HandleFunc("/.well-known/oauth-authorization-server", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"issuer": srv.URL, "authorization_endpoint": srv.URL + "/authorize", "token_endpoint": srv.URL + "/token",
			"registration_endpoint": srv.URL + "/register", "response_types_supported": []string{"code"}, "code_challenge_methods_supported": []string{"S256"},
			"grant_types_supported": []string{"authorization_code", "refresh_token"}, "token_endpoint_auth_methods_supported": []string{"none"}})
	})
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		in := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&in)
		in["client_id"], in["token_endpoint_auth_method"] = "uniflow-1", "none"
		reply(w, http.StatusCreated, in)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		code := r.FormValue("code") == "the-code" && r.FormValue("code_verifier") != ""
		renewal := n > 0 && r.FormValue("refresh_token") == fmt.Sprintf("refresh-%d", n)
		if r.FormValue("client_id") != "uniflow-1" || !code && !renewal {
			reply(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant"})
			return
		}
		n++
		reply(w, http.StatusOK, map[string]any{"access_token": fmt.Sprintf("access-%d", n), "refresh_token": fmt.Sprintf("refresh-%d", n), "token_type": "Bearer", "expires_in": 60})
	})
	return srv
}
