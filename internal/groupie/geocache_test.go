package groupie

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// G-U16: a missing cache file is normal: empty map, no error.
func TestLoadGeocacheMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "geocache.json") // fresh folder, so the file does not exist

	got, err := LoadGeocache(path)

	if err != nil {
		t.Fatalf("LoadGeocache() error = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("LoadGeocache() = %v, want an empty map", got)
	}
}

// G-U17: a cache file with invalid JSON is an error, not an empty cache.
func TestLoadGeocacheBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "geocache.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatalf("writing the test file: %v", err)
	}

	_, err := LoadGeocache(path)

	if err == nil {
		t.Errorf("LoadGeocache() error = nil, want an error for invalid JSON")
	}
}

// G-U18: a found result is saved to CachePath; only geocache.json is left in the folder.
func TestLocateSavesCacheFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "geocache.json")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 0  // no rate-limit wait in tests
	cfg.CachePath = path // save into the temp folder, never the real geocache.json
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	if _, err := g.Locate(context.Background(), "mainz-germany"); err != nil {
		t.Fatalf("Locate() error = %v, want nil", err)
	}

	got, err := LoadGeocache(path)
	if err != nil {
		t.Fatalf("LoadGeocache() error = %v, want nil", err)
	}
	want := map[string]Coordinates{"mainz-germany": {Lat: 49.5938, Lon: 8.15052}}
	if !maps.Equal(got, want) {
		t.Errorf("cache file = %v, want %v", got, want)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 1 {
		t.Errorf("files in folder = %v, want only geocache.json", names)
	}
}

// G-U19: a geocoder preloaded from the cache file answers without any request.
func TestLocateUsesPreloadedCache(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 0 // no rate-limit wait in tests
	want := Coordinates{Lat: 49.5938, Lon: 8.15052}
	cached := map[string]Coordinates{"mainz-germany": want} // as if LoadGeocache read it at startup
	g, err := NewGeocoder(cfg, cached)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	got, err := g.Locate(context.Background(), "mainz-germany")

	if err != nil {
		t.Fatalf("Locate() error = %v, want nil", err)
	}
	if got != want {
		t.Errorf("Locate() = %v, want %v", got, want)
	}
	if hits.Load() != 0 {
		t.Errorf("server hits = %d, want 0", hits.Load())
	}
}
