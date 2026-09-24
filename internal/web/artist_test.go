package web

import (
	"errors"
	"html/template"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"groupie-tracker/internal/groupie"
)

// fakeArtistFinder supplies catalogue values without starting a server or calling the API.
// Recording IDs also lets tests verify that invalid requests never reach the catalogue.
type fakeArtistFinder struct {
	artists   map[int]groupie.Artist
	lookupIDs []int
}

func (fake *fakeArtistFinder) FindArtist(id int) (groupie.Artist, bool) {
	fake.lookupIDs = append(fake.lookupIDs, id)
	artist, found := fake.artists[id]
	return artist, found
}

func artistTestTemplates(t *testing.T) *Templates {
	t.Helper()
	templates, err := LoadTemplates(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("load artist test templates: %v", err)
	}
	return templates
}

func artistTestFixture() groupie.Artist {
	return groupie.Artist{
		ID: 17, Name: "The <Signals>", ImageURL: "/static/images/artist-placeholder.svg",
		CreationYear: 2001,
		FirstAlbum:   time.Date(2003, time.July, 4, 0, 0, 0, 0, time.UTC),
		Members:      []string{"Member <One>", "Member Two"},
		Concerts: []groupie.ConcertGroup{
			{
				LocationKey: "los_angeles-usa",
				Dates: []time.Time{
					time.Date(2019, time.August, 20, 0, 0, 0, 0, time.UTC),
					time.Date(2019, time.August, 21, 0, 0, 0, 0, time.UTC),
				},
			},
			{
				LocationKey: "athens-greece",
				Dates: []time.Time{
					time.Date(2019, time.September, 1, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	}
}

func assertArtistHTMLResponse(t *testing.T, response *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, wantStatus, response.Body.String())
	}
	mediaType, params, err := mime.ParseMediaType(response.Header().Get("Content-Type"))
	if err != nil || mediaType != "text/html" || params["charset"] != "utf-8" {
		t.Fatalf("Content-Type = %q, want HTML with UTF-8 charset (parse error: %v)", response.Header().Get("Content-Type"), err)
	}
}

func TestArtistHandlerExistingArtist(t *testing.T) {
	artist := artistTestFixture()
	finder := &fakeArtistFinder{artists: map[int]groupie.Artist{artist.ID: artist}}
	handler := &artistHandler{finder: finder, templates: artistTestTemplates(t)}
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

	assertArtistHTMLResponse(t, response, http.StatusOK)
	if !reflect.DeepEqual(finder.lookupIDs, []int{17}) {
		t.Errorf("looked up IDs = %v, want [17]", finder.lookupIDs)
	}
	body := response.Body.String()
	for _, want := range []string{
		"<title>The &lt;Signals&gt; · Groupie Tracker</title>",
		"<h1>The &lt;Signals&gt;</h1>",
		`src="/static/images/artist-placeholder.svg"`,
		"<dt>Formed</dt><dd>2001</dd>",
		"<dt>First album</dt><dd>Jul 4, 2003</dd>",
		"<dt>Members</dt><dd>2</dd>",
		"<dt>Shows</dt><dd>3</dd>",
		"<li>Member &lt;One&gt;</li>", "<li>Member Two</li>",
		"Los Angeles, USA", "Athens, Greece",
		"Aug 20, 2019", "Aug 21, 2019", "Sep 1, 2019",
		`class="back-link" href="/"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("artist HTML is missing %q", want)
		}
	}
	for _, unwanted := range []string{"The <Signals>", "Member <One>", `class="error-page`, "Every band. Every stage."} {
		if strings.Contains(body, unwanted) {
			t.Errorf("artist HTML contains unexpected or unescaped content %q", unwanted)
		}
	}
	if strings.Count(body, "<!DOCTYPE html>") != 1 || strings.Count(body, "<main") != 1 {
		t.Error("artist response must contain one complete base/page document")
	}
}

func TestArtistHandlerEmptyConcerts(t *testing.T) {
	for _, tt := range []struct {
		name     string
		concerts []groupie.ConcertGroup
	}{
		{name: "nil concerts"},
		{name: "empty concerts", concerts: []groupie.ConcertGroup{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			artist := artistTestFixture()
			artist.Concerts = tt.concerts
			finder := &fakeArtistFinder{artists: map[int]groupie.Artist{artist.ID: artist}}
			handler := &artistHandler{finder: finder, templates: artistTestTemplates(t)}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			assertArtistHTMLResponse(t, response, http.StatusOK)
			body := response.Body.String()
			for _, want := range []string{"<h1>The &lt;Signals&gt;</h1>", "No concert dates available", "<dt>Shows</dt><dd>0</dd>"} {
				if !strings.Contains(body, want) {
					t.Errorf("empty-concert HTML is missing %q", want)
				}
			}
			if strings.Contains(body, `class="concert-card"`) {
				t.Error("empty concerts must not produce concert cards")
			}
		})
	}
}

func TestArtistHandlerClientErrors(t *testing.T) {
	for _, tt := range []struct {
		name      string
		method    string
		path      string
		status    int
		allow     string
		heading   string
		lookupIDs []int
	}{
		{name: "non-numeric ID", method: http.MethodGet, path: "/artists/abc", status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "zero ID", method: http.MethodGet, path: "/artists/0", status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "negative ID", method: http.MethodGet, path: "/artists/-2", status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "fractional ID", method: http.MethodGet, path: "/artists/1.5", status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "overflowing ID", method: http.MethodGet, path: "/artists/" + strings.Repeat("9", 40), status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "raw input stays private", method: http.MethodGet, path: "/artists/raw-input-canary%3Cscript%3E", status: http.StatusBadRequest, heading: "Invalid artist ID"},
		{name: "missing artist", method: http.MethodGet, path: "/artists/42", status: http.StatusNotFound, heading: "Artist not found", lookupIDs: []int{42}},
		{name: "unknown prefix", method: http.MethodGet, path: "/other/17", status: http.StatusNotFound, heading: "Page not found"},
		{name: "missing ID segment", method: http.MethodGet, path: "/artists", status: http.StatusNotFound, heading: "Page not found"},
		{name: "empty ID segment", method: http.MethodGet, path: "/artists/", status: http.StatusNotFound, heading: "Page not found"},
		{name: "extra segment", method: http.MethodGet, path: "/artists/17/extra", status: http.StatusNotFound, heading: "Page not found"},
		{name: "trailing slash", method: http.MethodGet, path: "/artists/17/", status: http.StatusNotFound, heading: "Page not found"},
		{name: "POST", method: http.MethodPost, path: "/artists/17", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "HEAD", method: http.MethodHead, path: "/artists/17", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "PUT", method: http.MethodPut, path: "/artists/17", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "OPTIONS", method: http.MethodOptions, path: "/artists/17", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "method before malformed ID", method: http.MethodPost, path: "/artists/abc", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "method before non-positive ID", method: http.MethodPost, path: "/artists/0", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "method before missing artist", method: http.MethodPost, path: "/artists/42", status: http.StatusMethodNotAllowed, allow: http.MethodGet, heading: "Method not allowed"},
		{name: "unknown route before method", method: http.MethodPost, path: "/unknown", status: http.StatusNotFound, heading: "Page not found"},
		{name: "extra segment before method", method: http.MethodPost, path: "/artists/17/extra", status: http.StatusNotFound, heading: "Page not found"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			artist := artistTestFixture()
			finder := &fakeArtistFinder{artists: map[int]groupie.Artist{artist.ID: artist}}
			handler := &artistHandler{finder: finder, templates: artistTestTemplates(t)}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequest(tt.method, tt.path, nil))

			assertArtistHTMLResponse(t, response, tt.status)
			if got := response.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
			if !reflect.DeepEqual(finder.lookupIDs, tt.lookupIDs) {
				t.Errorf("looked up IDs = %v, want %v", finder.lookupIDs, tt.lookupIDs)
			}
			body := response.Body.String()
			for _, want := range []string{
				"Skip to content", `class="error-page`, `href="/">Back to all artists`,
				`<p class="error-code">` + strconv.Itoa(tt.status) + `</p>`, tt.heading,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("client-error HTML is missing %q", want)
				}
			}
			for _, unwanted := range []string{"raw-input-canary", `class="artist-hero"`, "template:", "strconv.Atoi"} {
				if strings.Contains(body, unwanted) {
					t.Errorf("client-error HTML contains unexpected detail %q", unwanted)
				}
			}
			if strings.Count(body, "<!DOCTYPE html>") != 1 {
				t.Error("client-error response must contain one document, without an appended artist page")
			}
		})
	}
}

func TestArtistHandlerRenderFailure(t *testing.T) {
	const diagnostic = "/private/artist.go: sensitive render diagnostic"
	templates := artistTestTemplates(t)
	// Fail after writing a prefix to prove that the artist page is buffered.
	templates.artist = template.Must(template.New("broken-artist").Funcs(template.FuncMap{
		"fail": func() (string, error) { return "", errors.New(diagnostic) },
	}).Parse(`{{define "base"}}PARTIAL-ARTIST-OUTPUT{{fail}}{{end}}`))
	artist := artistTestFixture()
	finder := &fakeArtistFinder{artists: map[int]groupie.Artist{artist.ID: artist}}
	handler := &artistHandler{finder: finder, templates: templates}
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

	assertArtistHTMLResponse(t, response, http.StatusInternalServerError)
	body := response.Body.String()
	if !strings.Contains(body, "Something went wrong") || strings.Count(body, "<!DOCTYPE html>") != 1 {
		t.Error("artist render failure must produce the standalone internal-error document")
	}
	for _, unwanted := range []string{"PARTIAL-ARTIST-OUTPUT", diagnostic, "broken-artist", "template:"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("500 response leaks partial output or diagnostics: %q", unwanted)
		}
	}
}
