package bridge

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// proxyMCP passes an agent on to the MCP servers its run was given, which
// it reaches through the control plane. The agent's job token says which
// run it is and goes no further: neither it nor the worker has a server's
// secret.
func (b *Bridge) proxyMCP() (http.Handler, error) {
	server, err := url.Parse(strings.TrimRight(b.id.ServerURL, "/"))
	if err != nil {
		return nil, err
	}
	proxy := &httputil.ReverseProxy{
		FlushInterval: -1,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(server)
			r.Out.Header.Set("Authorization", "Bearer "+b.id.WorkerID+":"+b.id.Secret)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		run, ok := b.tools.Run(token)
		if !ok {
			http.Error(w, "this address is for the agent of a run", http.StatusForbidden)
			return
		}
		path := strings.NewReplacer("{id}", strconv.FormatInt(run, 10), "{server}", url.PathEscape(r.PathValue("server"))).Replace(protocol.RunMCPPath)
		out := r.Clone(r.Context())
		to, err := url.Parse(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out.URL = to
		proxy.ServeHTTP(w, out)
	}), nil
}
