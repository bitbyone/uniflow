package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bitbyone/uniflow/internal/server/api"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
)

// The internet may be let to /avatars, so only pictures are there.
func TestOnlyPicturesAreUnderAvatars(t *testing.T) {
	st := memstore.New()
	face := strings.Repeat("a", 64)
	if err := st.PutFace(t.Context(), face, []byte("png")); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	api.Routes(mux, api.Deps{Config: config.NewService(st, st, nil), SPA: fstest.MapFS{"index.html": {Data: []byte("SPA")}}})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for path, want := range map[string]int{
		face + ".png": http.StatusOK, "": http.StatusNotFound, "x": http.StatusNotFound,
		"%2fapi/threads": http.StatusNotFound, "api/threads": http.StatusNotFound,
	} {
		res, err := http.Get(srv.URL + "/avatars/" + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != want || strings.Contains(string(body), "SPA") {
			t.Errorf("/avatars/%s: %d %s", path, res.StatusCode, body)
		}
	}
}
