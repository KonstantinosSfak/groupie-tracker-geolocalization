package groupie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func validGeocoderConfig() GeocoderConfig {
	return GeocoderConfig{
		Client:      &http.Client{},
		BaseURL:     "http://example.test",
		UserAgent:   "Kostis",
		MinInterval: 10 * time.Millisecond,
	}
}

func TestNewGeocoderValidatesConfig(t *testing.T) {
	tests := []struct {
		name    string
		edit    func(c *GeocoderConfig)
		wantErr bool
	}{
		{name: "valid", edit: func(c *GeocoderConfig) {}, wantErr: false},
		{name: "empty user agent", edit: func(c *GeocoderConfig) { c.UserAgent = "" }, wantErr: true},
		{name: "nil client", edit: func(c *GeocoderConfig) { c.Client = nil }, wantErr: true},
		{name: "empty base url", edit: func(c *GeocoderConfig) { c.BaseURL = "" }, wantErr: true},
		{name: "negative interval", edit: func(c *GeocoderConfig) { c.MinInterval = -10 * time.Millisecond }, wantErr: true},
		{name: "zero interval", edit: func(c *GeocoderConfig) { c.MinInterval = 0 }, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validGeocoderConfig()    // fresh valid config for every case
			tt.edit(&cfg)                   // break at most one field
			_, err := NewGeocoder(cfg, nil) // only the validation error matters here

			if (err != nil) != tt.wantErr {
				t.Errorf("NewGeocoder() error = %v, wantErr %v", err, tt.wantErr)
			}

		})
	}
}

func TestSearchReturnsCoordinates(t *testing.T) {
	var gotPath, gotUserAgent string
	var gotQuery url.Values

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		gotUserAgent = r.Header.Get("User-Agent")
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 0 // no rate-limit wait in tests
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	got, err := g.search(context.Background(), "mainz, germany")

	if err != nil {
		t.Fatalf("search() error = %v", err)
	}
	want := Coordinates{Lat: 49.5938, Lon: 8.15052}

	if got != want {
		t.Errorf("search() = %v, want %v", got, want)
	}

	if gotPath != "/search" {
		t.Errorf("path = %q, want %q", gotPath, "/search")
	}

	if gotQuery.Get("q") != "mainz, germany" {
		t.Errorf("q = %q, want %q", gotQuery.Get("q"), "mainz, germany")
	}

	if gotQuery.Get("format") != "jsonv2" {
		t.Errorf("format = %q, want %q", gotQuery.Get("format"), "jsonv2")
	}

	if gotQuery.Get("limit") != "1" {
		t.Errorf("limit = %q, want %q", gotQuery.Get("limit"), "1")
	}

	if gotUserAgent != cfg.UserAgent {
		t.Errorf("User-Agent = %q, want %q", gotUserAgent, cfg.UserAgent)
	}
}

// TestSearchFailures covers G-U5…G-U7 and the empty array: every bad answer
// is an error, only [] is ErrLocationNotFound, and search never sends a
// second request on its own (retries belong to Locate).
func TestSearchFailures(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		body         string
		wantNotFound bool
	}{
		{name: "empty array", status: http.StatusOK, body: `[]`, wantNotFound: true},
		{name: "server error", status: http.StatusInternalServerError, body: ``, wantNotFound: false},
		{name: "not json", status: http.StatusOK, body: `not json`, wantNotFound: false},
		{name: "lat is letters", status: http.StatusOK, body: `[{"lat":"abc","lon":"8.1"}]`, wantNotFound: false},
		{name: "lat out of bounds", status: http.StatusOK, body: `[{"lat":"91","lon":"8.1"}]`, wantNotFound: false},
		{name: "lon out of bounds", status: http.StatusOK, body: `[{"lat":"0","lon":"181"}]`, wantNotFound: false},
		{name: "lat is not a number", status: http.StatusOK, body: `[{"lat":"NaN","lon":"8.1"}]`, wantNotFound: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hits := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()
			cfg := validGeocoderConfig()
			cfg.BaseURL = server.URL
			cfg.Client = server.Client()
			cfg.MinInterval = 0
			g, err := NewGeocoder(cfg, nil)

			if err != nil {
				t.Fatalf("NewGeocoder() error = %v", err)
			}
			_, err = g.search(context.Background(), "mainz, germany")

			if err == nil {
				t.Fatalf("search() error = nil, want an error")
			}
			if errors.Is(err, ErrLocationNotFound) != tt.wantNotFound {
				t.Errorf("errors.Is(err, ErrLocationNotFound) = %v, want %v", errors.Is(err, ErrLocationNotFound), tt.wantNotFound)
			}
			if hits != 1 {
				t.Errorf("server hits = %d, want 1", hits)
			}
		})
	}
}
