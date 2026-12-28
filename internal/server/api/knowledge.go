package api

import (
	"archive/tar"
	"fmt"
	"net/http"
	"path"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
)

// ItemDetail is a skill or document with its files.
type ItemDetail struct {
	knowledge.Item
	Files []ItemFile `json:"files"`
}

// ItemFile is one of an item's files; Text is empty when it is not text.
type ItemFile struct {
	Path       string `json:"path"`
	Text       string `json:"text"`
	Size       int    `json:"size"`
	Executable bool   `json:"executable"`
}

// knowledgeRoutes are the skills and documents, and who works with them.
func (a *API) knowledgeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/knowledge", handle(func(r *http.Request) (any, error) { return a.Knowledge.Registry(r.Context()) }))

	mux.HandleFunc("POST /api/knowledge/sources", handle(func(r *http.Request) (any, error) {
		var s knowledge.Source
		if err := decode(r, &s); err != nil {
			return nil, err
		}
		return a.Knowledge.AddSource(r.Context(), s)
	}))
	mux.HandleFunc("POST /api/knowledge/look", handle(func(r *http.Request) (any, error) {
		var in struct {
			URL string `json:"url"`
			Ref string `json:"ref"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return a.Knowledge.Look(r.Context(), in.URL, in.Ref)
	}))
	mux.HandleFunc("PUT /api/knowledge/sources/{id}", byID(func(r *http.Request, id int64) (any, error) {
		var in struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Knowledge.Describe(r.Context(), id, in.Name, in.Description)
	}))
	mux.HandleFunc("DELETE /api/knowledge/sources/{id}", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Knowledge.RemoveSource(r.Context(), id)
	}))
	mux.HandleFunc("POST /api/knowledge/sources/{id}/check", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Knowledge.Check(r.Context(), id)
	}))
	mux.HandleFunc("GET /api/knowledge/sources/{id}/changes", byID(func(r *http.Request, id int64) (any, error) {
		return a.Knowledge.Changes(r.Context(), id)
	}))
	mux.HandleFunc("POST /api/knowledge/sources/{id}/update", byID(func(r *http.Request, id int64) (any, error) {
		var in struct {
			Commit string `json:"commit"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return nil, a.Knowledge.Update(r.Context(), id, in.Commit)
	}))
	mux.HandleFunc("POST /api/knowledge/sources/{id}/share", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Knowledge.ShareSource(r.Context(), id)
	}))

	write := func(r *http.Request, id int64) (any, error) {
		var in struct {
			Kind      knowledge.Kind `json:"kind"`
			ProjectID int64          `json:"project_id"`
			Name      string         `json:"name"`
			Text      string         `json:"text"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return a.Knowledge.Write(r.Context(), knowledge.Item{ID: id, Kind: in.Kind, ProjectID: in.ProjectID, Name: in.Name}, in.Text)
	}
	mux.HandleFunc("POST /api/knowledge/items", handle(func(r *http.Request) (any, error) { return write(r, 0) }))
	mux.HandleFunc("PUT /api/knowledge/items/{id}", byID(write))
	mux.HandleFunc("GET /api/knowledge/items/{id}", byID(a.item))
	mux.HandleFunc("DELETE /api/knowledge/items/{id}", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Knowledge.RemoveItem(r.Context(), id)
	}))
	mux.HandleFunc("POST /api/knowledge/items/{id}/share", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.Knowledge.ShareItem(r.Context(), id)
	}))

	mux.HandleFunc("GET /api/runs/{id}/knowledge", byID(func(r *http.Request, id int64) (any, error) {
		given, err := a.Knowledge.Given(r.Context(), id)
		return append([]knowledge.Given{}, given...), err
	}))
	mux.HandleFunc("GET "+protocol.RunFilesPath, a.runFiles)
	mux.HandleFunc("GET "+protocol.RunAttachmentPath, a.runAttachment)
}

func byID(f func(r *http.Request, id int64) (any, error)) http.HandlerFunc {
	return handle(func(r *http.Request) (any, error) {
		id, err := pathID(r, "id")
		if err != nil {
			return nil, err
		}
		return f(r, id)
	})
}

func (a *API) item(r *http.Request, id int64) (any, error) {
	i, files, err := a.Knowledge.Item(r.Context(), id)
	if err != nil {
		return nil, err
	}
	d := ItemDetail{Item: i, Files: []ItemFile{}}
	for _, f := range files {
		v := ItemFile{Path: f.Path, Size: len(f.Data), Executable: f.Executable}
		if utf8.Valid(f.Data) {
			v.Text = string(f.Data)
		}
		d.Files = append(d.Files, v)
	}
	return d, nil
}

// runFiles hands a worker the files of a run it was given, as a tar.
func (a *API) runFiles(w http.ResponseWriter, r *http.Request) {
	worker := a.worker(r)
	if worker == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := pathID(r, "id")
	if err != nil {
		fail(w, err)
		return
	}
	files, err := a.Runs.Files(r.Context(), worker, id)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/x-tar")
	if err := writeTar(w, files); err != nil {
		// The connection broke; the worker sees that too.
		a.Log.Warn("send run files", "run", id, "worker", worker, "err", err)
	}
}

// runAttachment is a file of a run's thread, for its worker.
func (a *API) runAttachment(w http.ResponseWriter, r *http.Request) {
	worker := a.worker(r)
	if worker == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	run, err := pathID(r, "id")
	if err != nil {
		fail(w, err)
		return
	}
	id, err := pathID(r, "attachment")
	if err != nil {
		fail(w, err)
		return
	}
	att, err := a.Runs.Attachment(r.Context(), worker, run, id)
	if err != nil {
		fail(w, err)
		return
	}
	send(w, att, "attachment")
}

func writeTar(w http.ResponseWriter, files []knowledge.File) error {
	t := tar.NewWriter(w)
	for _, f := range files {
		h := &tar.Header{Typeflag: tar.TypeReg, Name: path.Clean(f.Path), Size: int64(len(f.Data)), Mode: 0o644}
		if f.Executable {
			h.Mode = 0o755
		}
		if err := t.WriteHeader(h); err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
		if _, err := t.Write(f.Data); err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
	}
	return t.Close()
}
