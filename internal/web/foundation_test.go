package web

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"groupie-tracker/internal/groupie"
)

type fakeLister struct {
	result  groupie.Result
	options groupie.FilterOptions
}

func (fake fakeLister) AllArtists() groupie.Result {
	return fake.result
}

func (fake fakeLister) FilterOptions() groupie.FilterOptions {
	return fake.options
}

// routerCatalogue adds empty search, detail, and suggestion behavior to a
// lister so route tests can build the full handler.
type routerCatalogue struct {
	CatalogueLister
}

func (routerCatalogue) FindArtist(int) (groupie.Artist, bool)        { return groupie.Artist{}, false }
func (routerCatalogue) Search(groupie.Criteria) groupie.Result       { return groupie.Result{} }
func (routerCatalogue) Suggestions(string, int) []groupie.Suggestion { return nil }

func foundationHandler(t *testing.T, catalogue CatalogueLister) http.Handler {
	t.Helper()
	root := filepath.Join("..", "..", "web")
	templates, err := LoadTemplates(filepath.Join(root, "templates"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHandler(templates, routerCatalogue{catalogue}, &fakeLocator{}, filepath.Join(root, "static"), log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func TestFoundationHomeResponse(t *testing.T) {
	handler := foundationHandler(t, fakeLister{options: groupie.FilterOptions{
		YearBounds:   groupie.YearBounds{CreationMin: 1970, CreationMax: 2008, AlbumMin: 1973, AlbumMax: 2010},
		MemberCounts: []int{1, 3}, Locations: []string{"los_angeles-usa"},
	}, result: groupie.Result{
		Artists: []groupie.ArtistSummary{{
			ID: 7, Name: "The <Signals>", ImageURL: "/static/images/artist-placeholder.svg",
			CreationYear: 2001, MemberCount: 2,
		}},
		Statistics: groupie.Statistics{Shows: 3, Locations: 2, Countries: 1},
	}})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q", got)
	}
	for _, want := range []string{"1 band", "3</strong><span>shows", `href="/artists/7"`, "The &lt;Signals&gt;", `value="los_angeles-usa"`, "Los Angeles, USA", "1 member"} {
		if !strings.Contains(response.Body.String(), want) {
			t.Errorf("GET / body does not contain %q", want)
		}
	}
	if strings.Contains(response.Body.String(), "The <Signals>") {
		t.Fatal("artist name was not escaped")
	}
}

func TestFoundationRoutes(t *testing.T) {
	handler := foundationHandler(t, fakeLister{})
	for _, tt := range []struct {
		name   string
		method string
		path   string
		status int
		allow  string
	}{
		{name: "health", method: http.MethodGet, path: "/healthz", status: http.StatusOK},
		{name: "static file", method: http.MethodGet, path: "/static/images/artist-placeholder.svg", status: http.StatusOK},
		{name: "unknown route", method: http.MethodGet, path: "/unknown", status: http.StatusNotFound},
		{name: "wrong method", method: http.MethodPost, path: "/", status: http.StatusMethodNotAllowed, allow: "GET"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(tt.method, tt.path, nil))
			if response.Code != tt.status {
				t.Fatalf("%s %s status = %d, want %d", tt.method, tt.path, response.Code, tt.status)
			}
			if tt.allow != "" && response.Header().Get("Allow") != tt.allow {
				t.Fatalf("Allow = %q, want %q", response.Header().Get("Allow"), tt.allow)
			}
		})
	}
}
