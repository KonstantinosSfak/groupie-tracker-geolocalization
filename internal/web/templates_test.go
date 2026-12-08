package web

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"groupie-tracker/internal/groupie"
)

func TestLoadTemplatesRejectsMissingOrInvalidTemplates(t *testing.T) {
	sourceDir := filepath.Join("..", "..", "web", "templates")
	pages := []string{"base.html", "home.html", "artist.html", "client-error.html", "internal-error.html"}

	for _, tt := range []struct {
		name   string
		change func(t *testing.T, dir string)
	}{
		{
			name: "missing required page",
			change: func(t *testing.T, dir string) {
				t.Helper()
				if err := os.Remove(filepath.Join(dir, "artist.html")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "invalid required page",
			change: func(t *testing.T, dir string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, "home.html"), []byte("{{if}}"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, page := range pages {
				contents, err := os.ReadFile(filepath.Join(sourceDir, page))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, page), contents, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			tt.change(t, dir)
			if _, err := LoadTemplates(dir); err == nil {
				t.Fatal("expected template loading to fail")
			}
		})
	}
}

func TestPageTemplateSets(t *testing.T) {
	dir := filepath.Join("..", "..", "web", "templates")
	loaded, err := LoadTemplates(dir)
	if err != nil {
		t.Fatalf("load page templates: %v", err)
	}
	sets := map[string]*template.Template{
		"home.html":         loaded.home,
		"artist.html":       loaded.artist,
		"client-error.html": loaded.clientError,
	}
	filters := map[string]string{
		"CreationMin": "", "CreationMax": "",
		"AlbumMin": "", "AlbumMax": "",
	}
	yearBounds := map[string]int{
		"CreationMin": 1960, "CreationMax": 2020,
		"AlbumMin": 1965, "AlbumMax": 2022,
	}
	tests := []struct {
		name string
		page string
		data any
		want string
	}{
		{
			name: "home",
			page: "home.html",
			data: map[string]any{
				"Title": "Discover artists", "Query": "<Queen>",
				"Filters": filters, "YearBounds": yearBounds, "ResultCount": 1,
				"Stats": []map[string]any{{"Value": 9, "Label": "shows"}},
				"Artists": []map[string]any{{
					"ID": 1, "Name": "Queen", "ImageURL": "https://example.com/queen.jpg",
					"CreationYear": 1970, "MemberCount": 4,
				}},
			},
			want: "Every band. Every stage.",
		},
		{
			name: "artist",
			page: "artist.html",
			data: map[string]any{
				"Title": "Queen", "ShowCount": 1,
				"Artist": map[string]any{
					"Name": "Queen", "ImageURL": "https://example.com/queen.jpg",
					"CreationYear": 1970, "FirstAlbum": "14-12-1973",
					"Members":  []string{"Freddie Mercury"},
					"Concerts": []map[string]any{{"Location": "London", "Dates": []map[string]any{{"Text": "10-12-2007"}}}},
				},
			},
			want: "Every stop",
		},
		{
			name: "client error",
			page: "client-error.html",
			data: map[string]any{
				"Title": "Not found", "Status": 404,
				"Heading": "Artist not found", "Message": "Try another artist.",
			},
			want: "Artist not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rendered bytes.Buffer
			if err := sets[tt.page].ExecuteTemplate(&rendered, "base", tt.data); err != nil {
				t.Fatalf("render template set: %v", err)
			}
			if !strings.Contains(rendered.String(), tt.want) {
				t.Fatalf("rendered page does not contain %q", tt.want)
			}
			if strings.Count(rendered.String(), "<main") != 1 {
				t.Fatal("page must have exactly one main landmark")
			}
			if tt.name == "home" {
				for _, want := range []string{
					`value="&lt;Queen&gt;"`,
					`href="/artists/1"`,
					"<h2>Queen</h2>",
					"Since 1970 · 4 members",
					"9</strong><span>shows",
					"1 band",
				} {
					if !strings.Contains(rendered.String(), want) {
						t.Errorf("rendered home page does not contain %q", want)
					}
				}
				if strings.Contains(rendered.String(), "<Queen>") {
					t.Fatal("search query was not HTML-escaped")
				}
			}
		})
	}
}

func TestHomeEmptyState(t *testing.T) {
	dir := filepath.Join("..", "..", "web", "templates")
	set, err := template.ParseFiles(filepath.Join(dir, "base.html"), filepath.Join(dir, "home.html"))
	if err != nil {
		t.Fatalf("parse home template set: %v", err)
	}
	var rendered bytes.Buffer
	if err := set.ExecuteTemplate(&rendered, "base", map[string]any{
		"ResultCount": 0,
		"YearBounds": map[string]int{
			"CreationMin": 1960, "CreationMax": 2020,
			"AlbumMin": 1965, "AlbumMax": 2022,
		},
		"Filters": map[string]string{},
	}); err != nil {
		t.Fatalf("render empty home page: %v", err)
	}
	if !strings.Contains(rendered.String(), "No artists found") ||
		!strings.Contains(rendered.String(), "0 bands") {
		t.Fatal("empty home page must show the no-results state and zero count")
	}
}

func TestHomeYearSliderSubmissionState(t *testing.T) {
	dir := filepath.Join("..", "..", "web", "templates")
	loaded, err := LoadTemplates(dir)
	if err != nil {
		t.Fatal(err)
	}
	data := homePageData{
		YearBounds: groupie.YearBounds{
			CreationMin: 1960, CreationMax: 2020,
			AlbumMin: 1965, AlbumMax: 2022,
		},
		Filters: yearFilterValues{CreationMin: "1980"},
	}
	var rendered bytes.Buffer
	if err := loaded.home.ExecuteTemplate(&rendered, "base", data); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), ` name="creationMin"`) ||
		!strings.Contains(rendered.String(), `value="1980"`) {
		t.Fatal("active creation bound must retain its submitted name and value")
	}
	if strings.Contains(rendered.String(), ` name="albumMin"`) {
		t.Fatal("unset album bound must not be submitted")
	}
}

func TestInternalErrorTemplateIsStandalone(t *testing.T) {
	path := filepath.Join("..", "..", "web", "templates", "internal-error.html")
	page, err := template.ParseFiles(path)
	if err != nil {
		t.Fatalf("parse internal error: %v", err)
	}
	var rendered bytes.Buffer
	if err := page.ExecuteTemplate(&rendered, "internal-error", nil); err != nil {
		t.Fatalf("render internal error: %v", err)
	}
	if !strings.Contains(rendered.String(), "Something went wrong") {
		t.Fatal("internal error message missing")
	}
}
