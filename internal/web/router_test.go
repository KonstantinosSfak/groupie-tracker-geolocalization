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

type fullFakeCatalogue struct {
	fakeLister
	fakeArtistFinder
	searchResult groupie.Result
}

func (fake *fullFakeCatalogue) Search(groupie.Criteria) groupie.Result       { return fake.searchResult }
func (fake *fullFakeCatalogue) Suggestions(string, int) []groupie.Suggestion { return nil }

func TestNewHandlerRoutes(t *testing.T) {
	root := filepath.Join("..", "..", "web")
	templates, err := LoadTemplates(filepath.Join(root, "templates"))
	if err != nil {
		t.Fatal(err)
	}
	catalogue := &fullFakeCatalogue{
		fakeLister: fakeLister{options: groupie.FilterOptions{Locations: []string{"nagoya-japan"}}},
		fakeArtistFinder: fakeArtistFinder{artists: map[int]groupie.Artist{
			1: {ID: 1, Name: "Queen"},
		}},
	}
	handler, err := NewHandler(templates, catalogue, &fakeLocator{}, filepath.Join(root, "static"), log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name   string
		method string
		path   string
		status int
		html   bool
		allow  string
	}{
		{name: "home", method: http.MethodGet, path: "/", status: http.StatusOK, html: true},
		{name: "artist", method: http.MethodGet, path: "/artists/1", status: http.StatusOK, html: true},
		{name: "absent artist", method: http.MethodGet, path: "/artists/2", status: http.StatusNotFound, html: true},
		{name: "bare artists path is not redirected", method: http.MethodGet, path: "/artists", status: http.StatusNotFound, html: true},
		{name: "search", method: http.MethodGet, path: "/search?q=queen", status: http.StatusOK, html: true},
		{name: "search wrong method", method: http.MethodPost, path: "/search", status: http.StatusMethodNotAllowed, html: true, allow: "GET"},
		{name: "suggestions", method: http.MethodGet, path: "/api/search/suggestions?q=qu", status: http.StatusOK},
		{name: "unknown route", method: http.MethodGet, path: "/unknown", status: http.StatusNotFound, html: true},
		{name: "home wrong method", method: http.MethodPost, path: "/", status: http.StatusMethodNotAllowed, html: true, allow: "GET"},
		{name: "health", method: http.MethodGet, path: "/healthz", status: http.StatusOK},
		// R6: the geocode route is registered. Without it the "/" fallback
		// would answer both with an HTML 404, not JSON 200 or 405 + Allow.
		{name: "geocode", method: http.MethodGet, path: "/api/geocode?location=nagoya-japan", status: http.StatusOK},
		{name: "geocode wrong method", method: http.MethodPost, path: "/api/geocode?location=nagoya-japan", status: http.StatusMethodNotAllowed, allow: "GET"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(tt.method, tt.path, nil))
			response := recorder.Result()
			defer response.Body.Close()

			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if tt.html && !strings.HasPrefix(response.Header.Get("Content-Type"), "text/html") {
				t.Errorf("Content-Type = %q, want HTML", response.Header.Get("Content-Type"))
			}
			if got := response.Header.Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
			// Proves the middleware chain wraps every route.
			if response.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Error("security headers missing")
			}
			if got := response.Header.Get("X-Frame-Options"); got != "DENY" {
				t.Errorf("X-Frame-Options = %q, want %q", got, "DENY")
			}
			if got := response.Header.Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
				t.Errorf("Referrer-Policy = %q, want %q", got, "strict-origin-when-cross-origin")
			}
		})
	}
}
