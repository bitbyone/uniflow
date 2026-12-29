// Package api is the control plane's HTTP interface: a REST API for the
// web UI, a stream of live events (SSE), and the SPA itself.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Subscriber gives a stream of live events. Implemented by bus.
type Subscriber interface {
	Subscribe() (<-chan core.LiveEvent, func())
}

type Deps struct {
	Config    *config.Service
	Projects  *projects.Service
	Fleet     *fleet.Service
	Threads   *threads.Service
	Plans     *plans.Service
	Runs      *runs.Service
	Knowledge *knowledge.Service
	MCPs      *mcps.Service
	Blocks    *blocks.Service
	Events    Subscriber
	SPA       fs.FS
	Log       *slog.Logger
	// SlackManifest is the Slack app manifest, served for the web UI to
	// create the app from.
	SlackManifest []byte
}

type API struct{ Deps }

// Routes registers the API and the SPA on mux.
func Routes(mux *http.ServeMux, d Deps) {
	a := &API{d}
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { reply(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /api/events", a.events)

	a.configRoutes(mux)

	mux.HandleFunc("GET /api/workers", handle(func(r *http.Request) (any, error) { return a.Fleet.Survey(r.Context()) }))
	mux.HandleFunc("POST "+protocol.RegisterPath, handle(func(r *http.Request) (any, error) {
		var reg protocol.Register
		if err := decode(r, &reg); err != nil {
			return nil, err
		}
		return nil, a.Fleet.Register(r.Context(), reg)
	}))
	mux.HandleFunc("POST /api/workers/{id}/approve", handle(func(r *http.Request) (any, error) {
		return nil, a.Fleet.Approve(r.Context(), r.PathValue("id"))
	}))
	mux.HandleFunc("PUT /api/workers/{id}/settings", handle(func(r *http.Request) (any, error) {
		var set protocol.WorkerSettings
		if err := decode(r, &set); err != nil {
			return nil, err
		}
		return nil, a.Fleet.Configure(r.Context(), r.PathValue("id"), set)
	}))
	mux.HandleFunc("DELETE /api/workers/{id}", handle(func(r *http.Request) (any, error) {
		return nil, a.Fleet.Remove(r.Context(), r.PathValue("id"))
	}))
	a.setupRoutes(mux)

	mux.HandleFunc("GET /api/threads", handle(func(r *http.Request) (any, error) {
		project, _ := strconv.ParseInt(r.URL.Query().Get("project"), 10, 64)
		return a.Threads.List(r.Context(), threads.Filter{ProjectID: project, Limit: 200})
	}))
	mux.HandleFunc("POST /api/threads", handle(func(r *http.Request) (any, error) {
		var in struct {
			ProjectID int64  `json:"project_id"`
			Text      string `json:"text"`
			By        string `json:"by"`
			Lead      string `json:"lead"`
			Flow      string `json:"flow"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return a.Threads.Open(r.Context(), threads.NewThread{ProjectID: in.ProjectID, Text: in.Text, By: by(in.By), Lead: in.Lead, Flow: in.Flow})
	}))
	mux.HandleFunc("GET /api/threads/{id}", handle(a.thread))
	mux.HandleFunc("GET /api/threads/{id}/events", handle(func(r *http.Request) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		return a.Threads.Events(r.Context(), id, after)
	}))
	mux.HandleFunc("POST /api/threads/{id}/messages", handle(func(r *http.Request) (any, error) {
		var in struct{ Text, By string }
		id, err := pathID(r, "id")
		if err == nil {
			err = decode(r, &in)
		}
		if err != nil {
			return nil, err
		}
		return a.Threads.Post(r.Context(), id, in.Text, by(in.By), "")
	}))
	mux.HandleFunc("POST /api/threads/{id}/close", handle(func(r *http.Request) (any, error) {
		var in struct{ By string }
		id, err := pathID(r, "id")
		if err == nil {
			err = decode(r, &in)
		}
		if err != nil {
			return nil, err
		}
		return nil, a.Threads.Close(r.Context(), id, by(in.By))
	}))
	mux.HandleFunc("POST /api/questions/{id}/answer", handle(func(r *http.Request) (any, error) {
		var in struct{ Answer, By string }
		id, err := pathID(r, "id")
		if err == nil {
			err = decode(r, &in)
		}
		if err != nil {
			return nil, err
		}
		return nil, a.Threads.Answer(r.Context(), id, in.Answer, by(in.By))
	}))
	mux.HandleFunc("GET /api/runs/{id}/logs", handle(func(r *http.Request) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		return a.Runs.Logs(r.Context(), id, after, 2000)
	}))
	mux.HandleFunc("GET /api/attachments/{id}", a.attachment)

	mux.Handle("/", spa(d.SPA))
}

// configRoutes are the configuration's: personas, projects and settings,
// with the Slack app's manifest.
func (a *API) configRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/personas", handle(func(r *http.Request) (any, error) { return a.Config.Personas(r.Context()) }))
	mux.HandleFunc("PUT /api/personas/{name}", handle(func(r *http.Request) (any, error) {
		var p config.Persona
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		p.Name = r.PathValue("name")
		return a.Config.SavePersona(r.Context(), p)
	}))

	a.faceRoutes(mux)

	// What uniflow itself tells agents: its texts, which the person may
	// change, and its tools as agents see them.
	mux.HandleFunc("GET /api/texts", handle(func(r *http.Request) (any, error) {
		texts, err := a.Config.Texts(r.Context())
		return map[string]any{"texts": texts, "tools": protocol.Tools}, err
	}))
	mux.HandleFunc("PUT /api/texts/{key}", handle(func(r *http.Request) (any, error) {
		var in struct{ Text string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Config.SaveText(r.Context(), config.TextKey(r.PathValue("key")), in.Text)
	}))
	mux.HandleFunc("DELETE /api/texts/{key}", handle(func(r *http.Request) (any, error) {
		return nil, a.Config.ResetText(r.Context(), config.TextKey(r.PathValue("key")))
	}))

	mux.HandleFunc("GET /api/slack/manifest", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(a.SlackManifest)
	})

	mux.HandleFunc("GET /api/projects", handle(func(r *http.Request) (any, error) { return a.Projects.List(r.Context()) }))
	// A flow as the editor has it: read and checked against the project's
	// team, every error found.
	mux.HandleFunc("POST /api/projects/{id}/flows/check", handle(func(r *http.Request) (any, error) {
		var in struct {
			Source string `json:"source"`
		}
		id, err := pathID(r, "id")
		if err == nil {
			err = decode(r, &in)
		}
		if err != nil {
			return nil, err
		}
		p, err := a.Projects.Get(r.Context(), id)
		if err != nil {
			return nil, err
		}
		def, errs := projects.ParseFlow(in.Source, p)
		return map[string]any{"flow": def, "errors": append([]string{}, errs...)}, nil
	}))
	a.planRoutes(mux)
	a.knowledgeRoutes(mux)
	a.mcpRoutes(mux)
	a.blockRoutes(mux)
	mux.HandleFunc("GET /api/flows/example", handle(func(*http.Request) (any, error) {
		return map[string]string{"source": projects.ExampleFlow}, nil
	}))
	mux.HandleFunc("GET /api/overview", handle(func(r *http.Request) (any, error) { return a.Runs.Now(r.Context()) }))
	mux.HandleFunc("GET /api/projects/{id}/overview", handle(func(r *http.Request) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		if _, err := a.Projects.Get(r.Context(), id); err != nil {
			return nil, err
		}
		return a.Runs.ProjectOverview(r.Context(), id)
	}))
	// A persona in a project: all it would be given now.
	mux.HandleFunc("GET /api/projects/{id}/personas/{name}", handle(func(r *http.Request) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		return a.Runs.Preview(r.Context(), id, r.PathValue("name"))
	}))
	mux.HandleFunc("POST /api/projects", handle(func(r *http.Request) (any, error) {
		var p projects.Project
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		p.ID = 0
		return a.Projects.Save(r.Context(), p)
	}))
	mux.HandleFunc("PUT /api/projects/{id}", handle(func(r *http.Request) (any, error) {
		var p projects.Project
		if err := decode(r, &p); err != nil {
			return nil, err
		}
		id, err := pathID(r, "id")
		p.ID = id
		if err != nil {
			return nil, err
		}
		return a.Projects.Save(r.Context(), p)
	}))

	// Who may apply plans from Slack, and who could be named.
	mux.HandleFunc("GET /api/approvers", handle(func(r *http.Request) (any, error) {
		as, err := a.Config.Approvers(r.Context())
		if err != nil {
			return nil, err
		}
		people, err := a.Plans.People(r.Context())
		out := map[string]any{"approvers": append([]config.Approver{}, as...), "people": people}
		if err != nil {
			out["people"], out["problem"] = []any{}, err.Error()
		}
		return out, nil
	}))
	// The personas' own Slack apps.
	mux.HandleFunc("GET /api/slack/apps", handle(func(r *http.Request) (any, error) {
		apps, err := a.Config.SlackAppList(r.Context())
		return append([]config.SlackApp{}, apps...), err
	}))
	mux.HandleFunc("PUT /api/slack/apps/{persona}", handle(func(r *http.Request) (any, error) {
		return nil, a.Config.GiveSlackApp(r.Context(), r.PathValue("persona"))
	}))
	mux.HandleFunc("DELETE /api/slack/apps/{persona}", handle(func(r *http.Request) (any, error) {
		return nil, a.Config.TakeSlackApp(r.Context(), r.PathValue("persona"))
	}))
	// The channels of the projects and rooms, by name and as they are.
	mux.HandleFunc("GET /api/slack/channels", handle(func(r *http.Request) (any, error) { return a.Plans.ProjectChannels(r.Context()) }))
	mux.HandleFunc("PUT /api/approvers", handle(func(r *http.Request) (any, error) {
		var as []config.Approver
		if err := decode(r, &as); err != nil {
			return nil, err
		}
		return nil, a.Config.SetApprovers(r.Context(), as)
	}))

	mux.HandleFunc("GET /api/settings", handle(func(r *http.Request) (any, error) {
		st, err := a.Config.Settings(r.Context())
		return st.View(), err
	}))
	mux.HandleFunc("PUT /api/settings", handle(func(r *http.Request) (any, error) {
		var c config.SettingsChange
		if err := decode(r, &c); err != nil {
			return nil, err
		}
		st, err := a.Config.ChangeSettings(r.Context(), c)
		return st.View(), err
	}))
}

// setupRoutes set the workers' machines up: the tokens handed out to them,
// whose values are only ever written, and the agents' sign-ins.
func (a *API) setupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tokens", handle(func(r *http.Request) (any, error) { return a.Fleet.Tokens(r.Context()) }))
	mux.HandleFunc("PUT /api/tokens", handle(func(r *http.Request) (any, error) {
		var in struct {
			protocol.Token
			Value string `json:"value"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Fleet.SetToken(r.Context(), in.Token, in.Value)
	}))
	mux.HandleFunc("DELETE /api/tokens", handle(func(r *http.Request) (any, error) {
		var t protocol.Token
		if err := decode(r, &t); err != nil {
			return nil, err
		}
		return nil, a.Fleet.RemoveToken(r.Context(), t)
	}))
	mux.HandleFunc("POST /api/workers/{id}/sign-ins/check", handle(func(r *http.Request) (any, error) {
		var in struct{ Env string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Fleet.CheckSignIns(r.Context(), r.PathValue("id"), in.Env)
	}))
	mux.HandleFunc("POST /api/workers/{id}/sign-ins", handle(func(r *http.Request) (any, error) {
		var in struct{ Env, Agent string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return a.Fleet.StartSignIn(r.Context(), r.PathValue("id"), in.Env, in.Agent)
	}))
	mux.HandleFunc("GET /api/sign-ins/{id}", handle(func(r *http.Request) (any, error) {
		return a.Fleet.GetSignIn(r.Context(), r.PathValue("id"))
	}))
	mux.HandleFunc("POST /api/sign-ins/{id}/input", handle(func(r *http.Request) (any, error) {
		var in struct{ Text string }
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Fleet.TypeIntoSignIn(r.Context(), r.PathValue("id"), in.Text)
	}))
	mux.HandleFunc("POST /api/sign-ins/{id}/stop", handle(func(r *http.Request) (any, error) {
		return nil, a.Fleet.StopSignIn(r.Context(), r.PathValue("id"))
	}))
}

// ThreadDetail is a thread with all that belongs to it.
type ThreadDetail struct {
	Thread    threads.Thread     `json:"thread"`
	Project   projects.Project   `json:"project"`
	Messages  []threads.Message  `json:"messages"`
	Questions []threads.Question `json:"questions"`
	// Flow is where the thread's flow is, if it runs one.
	Flow *threads.FlowRun `json:"flow"`
	Runs []runs.Run       `json:"runs"`
}

func (a *API) thread(r *http.Request) (any, error) {
	ctx := r.Context()
	id, err := pathID(r, "id")
	if err != nil {
		return nil, err
	}
	var d ThreadDetail
	if d.Thread, err = a.Threads.Get(ctx, id); err != nil {
		return nil, err
	}
	if d.Project, err = a.Projects.Get(ctx, d.Thread.ProjectID); err != nil {
		return nil, err
	}
	if d.Messages, err = a.Threads.Messages(ctx, id, 0); err != nil {
		return nil, err
	}
	if d.Questions, err = a.Threads.Questions(ctx, id); err != nil {
		return nil, err
	}
	if fr, ok, err := a.Threads.FlowRun(ctx, id); err != nil {
		return nil, err
	} else if ok {
		d.Flow = &fr
	}
	d.Runs, err = a.Runs.List(ctx, id)
	return d, err
}

func (a *API) attachment(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, err)
		return
	}
	att, err := a.Threads.Attachment(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	// Anything but a picture, a page above all, is saved and not shown: it
	// would act as uniflow's own.
	how := "attachment"
	if att.Picture() {
		how = "inline"
	}
	send(w, att, how)
}

func send(w http.ResponseWriter, att threads.Attachment, how string) {
	w.Header().Set("Content-Type", att.MIME)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType(how, map[string]string{"filename": att.Name}))
	_, _ = w.Write(att.Data)
}

// events streams live events as Server-Sent Events.
func (a *API) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, done := a.Events.Subscribe()
	defer done()
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
		case e, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(e)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		}
		flusher.Flush()
	}
}

// spa serves the built web UI, and index.html for any path it does not
// know, so that the client-side router takes over.
func spa(dist fs.FS) http.Handler {
	files := http.FileServerFS(dist)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" && path != "index.html" {
			if _, err := fs.Stat(dist, path); err == nil {
				files.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "The web UI is not built: run `make web` and rebuild the server.", http.StatusNotFound)
			return
		}
		// Always fresh, so that a new build's assets are picked up.
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
}

func handle(f func(r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := f(r)
		if err != nil {
			fail(w, err)
			return
		}
		if v == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		reply(w, v)
	}
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, core.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, core.ErrInvalid):
		code = http.StatusBadRequest
	case errors.Is(err, core.ErrConflict):
		code = http.StatusConflict
	case errors.Is(err, context.Canceled):
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func decode(r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v); err != nil {
		return fmt.Errorf("request body: %w: %w", err, core.ErrInvalid)
	}
	return nil
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s %q: %w", name, r.PathValue(name), core.ErrInvalid)
	}
	return id, nil
}

// by is who did something in the web UI; there is no login yet.
func by(name string) string {
	if strings.TrimSpace(name) == "" {
		return "web"
	}
	return name
}
