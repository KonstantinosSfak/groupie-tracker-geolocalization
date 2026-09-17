package web

import (
	"bytes"
	"html/template"
	"path/filepath"
	"strings"
	"testing"
)

func TestPageTemplateSets(t *testing.T) {
	dir := filepath.Join("..", "..", "web", "templates")
	filters := map[string]string{
		"CreationMin": "", "CreationMax": "",
		"AlbumMin": "", "AlbumMax": "",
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
				"Filters": filters, "ResultCount": 1,
				"Artists": []map[string]any{{
					"ID": 1, "Name": "Queen", "ImageURL": "https://example.com/queen.jpg",
					"CreationYear": 1970, "MemberCount": 4, "FirstAlbum": "14-12-1973",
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
					"Concerts": []map[string]any{{"Location": "London", "Dates": []string{"10-12-2007"}}},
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
			set, err := template.ParseFiles(filepath.Join(dir, "base.html"), filepath.Join(dir, tt.page))
			if err != nil {
				t.Fatalf("parse template set: %v", err)
			}
			var rendered bytes.Buffer
			if err := set.ExecuteTemplate(&rendered, "base", tt.data); err != nil {
				t.Fatalf("render template set: %v", err)
			}
			if !strings.Contains(rendered.String(), tt.want) {
				t.Fatalf("rendered page does not contain %q", tt.want)
			}
			if strings.Count(rendered.String(), "<main") != 1 {
				t.Fatal("page must have exactly one main landmark")
			}
			if tt.name == "home" && strings.Contains(rendered.String(), "<Queen>") {
				t.Fatal("search query was not HTML-escaped")
			}
		})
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
