package web

import (
	"fmt"
	"html/template"
	"path/filepath"
)

// Templates holds separately parsed page sets so each page can define content.
type Templates struct {
	home          *template.Template
	artist        *template.Template
	clientError   *template.Template
	internalError *template.Template
}

// LoadTemplates parses every required template before the server starts.
func LoadTemplates(dir string) (*Templates, error) {
	home, err := loadPage(dir, "home.html")
	if err != nil {
		return nil, err
	}
	artist, err := loadPage(dir, "artist.html")
	if err != nil {
		return nil, err
	}
	clientError, err := loadPage(dir, "client-error.html")
	if err != nil {
		return nil, err
	}

	internalError, err := template.ParseFiles(filepath.Join(dir, "internal-error.html"))
	if err != nil {
		return nil, fmt.Errorf("parse internal error template: %w", err)
	}
	if internalError.Lookup("internal-error") == nil {
		return nil, fmt.Errorf("internal error template must define internal-error")
	}

	return &Templates{
		home:          home,
		artist:        artist,
		clientError:   clientError,
		internalError: internalError,
	}, nil
}

func loadPage(dir, page string) (*template.Template, error) {
	set, err := template.ParseFiles(filepath.Join(dir, "base.html"), filepath.Join(dir, page))
	if err != nil {
		return nil, fmt.Errorf("parse %s template set: %w", page, err)
	}
	if set.Lookup("base") == nil || set.Lookup("content") == nil {
		return nil, fmt.Errorf("%s template set must define base and content", page)
	}
	return set, nil
}
