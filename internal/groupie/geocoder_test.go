package groupie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// validGeocoderConfig returns a fresh config that NewGeocoder accepts; tests change only what they need.
func validGeocoderConfig() GeocoderConfig {
	return GeocoderConfig{
		Client:      &http.Client{},
		BaseURL:     "http://example.test",
		UserAgent:   "Kostis",
		MinInterval: 10 * time.Millisecond,
	}
}

// G-U14: NewGeocoder rejects each broken field on its own; a valid config and a zero MinInterval are accepted.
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

// G-U1, G-U2: search parses the subject's Mainz answer and sends /search with q, format=jsonv2, limit=1 and the User-Agent.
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
			var hits atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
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
			if hits.Load() != 1 {
				t.Errorf("server hits = %d, want 1", hits.Load())
			}
		})
	}
}

// geocodeQueries turns a key into "place, country" then "place" (one query when there is no country).
func TestGeocodeQueries(t *testing.T) {
	tests := []struct {
		key  string
		want []string
	}{
		{key: "los_angeles-usa", want: []string{"los angeles, usa", "los angeles"}},
		{key: "mainz", want: []string{"mainz"}},
		{key: "penrose-new_zealand", want: []string{"penrose, new zealand", "penrose"}},
		{key: "florence-italy", want: []string{"florence, italy", "florence"}},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := geocodeQueries(tt.key)
			if !slices.Equal(got, tt.want) {
				t.Errorf("geocodeQueries(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}

// fakeReply is what the fake geocoding server sends for one query.
type fakeReply struct {
	status int
	body   string
}

// G-U1, G-U3, G-U4, G-U15, G-U5: Locate retries with the place alone only on "not found"; any other error stops it.
func TestLocate(t *testing.T) {
	mainz := `[{"lat":"49.59380","lon":"8.15052"}]`

	tests := []struct {
		name         string
		key          string
		replies      map[string]fakeReply // by q; a missing q gets 200 []
		wantQueries  []string             // order and count of requests
		want         Coordinates
		wantErr      bool
		wantNotFound bool
	}{
		{
			name:        "G-U1 found on first query",
			key:         "mainz-germany",
			replies:     map[string]fakeReply{"mainz, germany": {http.StatusOK, mainz}},
			wantQueries: []string{"mainz, germany"},
			want:        Coordinates{Lat: 49.5938, Lon: 8.15052},
		},
		{
			name:        "G-U3 retry with the place alone",
			key:         "penrose-new_zealand",
			replies:     map[string]fakeReply{"penrose": {http.StatusOK, `[{"lat":"-36.9","lon":"174.8"}]`}},
			wantQueries: []string{"penrose, new zealand", "penrose"},
			want:        Coordinates{Lat: -36.9, Lon: 174.8},
		},
		{
			name:         "G-U4 both queries empty",
			key:          "penrose-new_zealand",
			replies:      nil,
			wantQueries:  []string{"penrose, new zealand", "penrose"},
			wantErr:      true,
			wantNotFound: true,
		},
		{
			name:         "G-U15 place without country",
			key:          "mainz",
			replies:      nil,
			wantQueries:  []string{"mainz"},
			wantErr:      true,
			wantNotFound: true,
		},
		{
			name:         "G-U5 server error stops the retry",
			key:          "penrose-new_zealand",
			replies:      map[string]fakeReply{"penrose, new zealand": {http.StatusInternalServerError, ``}},
			wantQueries:  []string{"penrose, new zealand"},
			wantErr:      true,
			wantNotFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queries []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query().Get("q")
				queries = append(queries, q)
				reply, ok := tt.replies[q]
				if !ok {
					reply = fakeReply{http.StatusOK, `[]`}
				}
				w.WriteHeader(reply.status)
				io.WriteString(w, reply.body)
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

			got, err := g.Locate(context.Background(), tt.key)

			if !slices.Equal(queries, tt.wantQueries) {
				t.Errorf("queries = %q, want %q", queries, tt.wantQueries)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("Locate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if errors.Is(err, ErrLocationNotFound) != tt.wantNotFound {
				t.Errorf("errors.Is(err, ErrLocationNotFound) = %v, want %v", errors.Is(err, ErrLocationNotFound), tt.wantNotFound)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Locate() = %v, want %v", got, tt.want)
			}
		})
	}
}

// G-U8: locating the same key twice sends one request and returns equal results.
func TestLocateCachesFoundResult(t *testing.T) {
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
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	first, err1 := g.Locate(context.Background(), "mainz-germany")
	second, err2 := g.Locate(context.Background(), "mainz-germany")

	if err1 != nil || err2 != nil {
		t.Fatalf("Locate() errors = %v, %v; want nil, nil", err1, err2)
	}
	if first != second {
		t.Errorf("second Locate() = %v, want %v", second, first)
	}

	if hits.Load() != 1 {
		t.Errorf("server hits = %d, want 1", hits.Load())
	}
}

// G-U9: locating a not-found key twice sends no request the second time and returns ErrLocationNotFound both times.
func TestLocateCachesNotFound(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, `[]`)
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

	_, err1 := g.Locate(context.Background(), "mainz-germany")
	_, err2 := g.Locate(context.Background(), "mainz-germany")

	if !errors.Is(err1, ErrLocationNotFound) || !errors.Is(err2, ErrLocationNotFound) {
		t.Fatalf("Locate() errors = %v, %v; want ErrLocationNotFound", err1, err2)
	}
	if hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2", hits.Load())
	}
}

// G-U10: an upstream failure is not remembered; the next Locate of the same key asks again and succeeds.
func TestLocateDoesNotCacheUpstreamError(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError) // short outage on the first request only
			return
		}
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

	_, err1 := g.Locate(context.Background(), "mainz-germany")
	second, err2 := g.Locate(context.Background(), "mainz-germany")

	if err1 == nil || errors.Is(err1, ErrLocationNotFound) {
		t.Fatalf("first Locate() error = %v, want an upstream error (not ErrLocationNotFound)", err1)
	}
	if err2 != nil {
		t.Fatalf("second Locate() error = %v, want nil", err2)
	}
	want := Coordinates{Lat: 49.5938, Lon: 8.15052}
	if second != want {
		t.Errorf("second Locate() = %v, want %v", second, want)
	}
	if hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2", hits.Load())
	}
}

// G-U11: two different keys; the second request reaches the server at least MinInterval after the first.
func TestLocateWaitsMinInterval(t *testing.T) {
	var mu sync.Mutex
	var times []time.Time

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		times = append(times, time.Now())
		mu.Unlock()
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 50 * time.Millisecond // small gap so the test stays fast
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	_, err1 := g.Locate(context.Background(), "mainz-germany")
	_, err2 := g.Locate(context.Background(), "berlin-germany")

	if err1 != nil || err2 != nil {
		t.Fatalf("Locate() errors = %v, %v; want nil, nil", err1, err2)
	}
	mu.Lock()
	defer mu.Unlock()

	if len(times) != 2 {
		t.Fatalf("len(times) = %v; want 2", len(times))
	}
	if times[1].Sub(times[0]) < cfg.MinInterval {
		t.Errorf("times[1].Sub(times[0]) = %v, want >= %v", times[1].Sub(times[0]), cfg.MinInterval)
	}
}

// G-U12: a canceled context stops the wait for the gap; no request is sent.
func TestLocateStopsWaitingWhenCanceled(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 2 * time.Second // long gap, so the second Locate has to wait
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	_, err1 := g.Locate(context.Background(), "mainz-germany")

	if err1 != nil {
		t.Fatalf("Locate() errors = %v, want nil", err1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the visitor leaves before the second call even starts
	start := time.Now()
	_, err2 := g.Locate(ctx, "berlin-germany")
	elapsed := time.Since(start)

	if !errors.Is(err2, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err2)
	}

	if hits.Load() != 1 {
		t.Errorf("server hits = %d, want 1", hits.Load())
	}
	if elapsed >= cfg.MinInterval/2 {
		t.Errorf("Locate() took %v, want < %v", elapsed, cfg.MinInterval/2)
	}
}

// G-U13: 10 goroutines locate the same key at once; only one request reaches the server.
func TestLocateSameKeyConcurrently(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 0 // counting requests, not timing them
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := g.Locate(context.Background(), "mainz-germany"); err != nil {
				t.Errorf("Locate() error = %v, want nil", err) // Errorf, not Fatalf: we are in a goroutine
			}
		}()
	}
	wg.Wait() // wait until all 10 have finished

	if hits.Load() != 1 {
		t.Errorf("server hits = %d, want 1", hits.Load())
	}
}

// G-U20: WarmUp counts each key in exactly one field; a preloaded key sends no request.
func TestWarmUpCountsEachKey(t *testing.T) {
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

	got := g.WarmUp(context.Background(), []string{"mainz-germany", "nagoya-japan", "osaka-japan"})
	wantReport := WarmUpReport{Cached: 1, Found: 2}

	if got != wantReport {
		t.Errorf("WarmUpReport error = %+v want %+v", got, wantReport)
	}

	if hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2", hits.Load())
	}
}

// G-U21: the fake server cancels on the second hit and never answers it; WarmUp returns within 1 s and counts only the first key.
func TestWarmUpStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)

		if n == 1 {
			io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
		} else {
			cancel()
			<-r.Context().Done() // hold the request until the client gives up
		}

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
	done := make(chan WarmUpReport, 1) // room for one value, so the goroutine can finish even after a timeout
	go func() {
		done <- g.WarmUp(ctx, []string{"mainz-germany", "nagoya-japan", "osaka-japan"})
	}()
	wantReport := WarmUpReport{Found: 1}
	select {
	case report := <-done:
		if report != wantReport {
			t.Errorf("WarmUpReport error = %+v want %+v", report, wantReport)
		}
	case <-time.After(time.Second):
		t.Fatalf("WarmUp did not return within 1s")
	}

	if hits.Load() != 2 {
		t.Errorf("server hits = %d, want 2", hits.Load())
	}
}

// G-U22: while a visitor holds the slot, the warm-up does not queue for it, so a
// second visitor that arrives later still goes before the next warm-up key.
func TestWarmUpLetsVisitorGoFirst(t *testing.T) {
	var mu sync.Mutex
	var queries []string             // order in which the server saw the queries
	v1Arrived := make(chan struct{}) // closed by the server when the first visitor's request arrives
	release := make(chan struct{})   // closed by the test to let the first visitor's request finish

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		mu.Lock()
		queries = append(queries, q)
		mu.Unlock()
		if q == "nagoya, japan" {
			close(v1Arrived)
			<-release // hold the first visitor in flight
		}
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
	ctx := context.Background()

	// Visitor 1 takes the slot and is held by the server.
	doneV1 := make(chan error, 1)
	go func() {
		_, err := g.Locate(ctx, "nagoya-japan")
		doneV1 <- err
	}()
	<-v1Arrived

	// The warm-up starts while visitor 1 is in flight. Without priority it
	// would now queue for the slot ahead of visitor 2; the short sleep gives
	// it time to do so, so the test fails when the priority is missing.
	doneWarm := make(chan WarmUpReport, 1) // room for one value, so the goroutine can finish even after a timeout
	go func() {
		doneWarm <- g.WarmUp(ctx, []string{"mainz-germany"})
	}()
	time.Sleep(20 * time.Millisecond)

	// Visitor 2 arrives later and queues for the slot.
	doneV2 := make(chan error, 1)
	go func() {
		_, err := g.Locate(ctx, "osaka-japan")
		doneV2 <- err
	}()
	deadline := time.Now().Add(time.Second)
	for g.visitors.Load() != 2 {
		if time.Now().After(deadline) {
			t.Fatal("visitor 2 was not counted within 1s")
		}
		time.Sleep(time.Millisecond)
	}

	close(release)

	for _, done := range []chan error{doneV1, doneV2} {
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Locate() error = %v, want nil", err)
			}
		case <-time.After(time.Second):
			t.Fatal("Locate did not return within 1s")
		}
	}

	wantReport := WarmUpReport{Found: 1}
	select {
	case report := <-doneWarm:
		if report != wantReport {
			t.Errorf("WarmUp() = %+v, want %+v", report, wantReport)
		}
	case <-time.After(time.Second):
		t.Fatal("WarmUp did not return within 1s")
	}

	mu.Lock()
	got := slices.Clone(queries)
	mu.Unlock()
	want := []string{"nagoya, japan", "osaka, japan", "mainz, germany"}
	if !slices.Equal(got, want) {
		t.Errorf("queries = %q, want %q", got, want)
	}
}

// G-U23: a found key whose cache file cannot be written counts as Found and as a SaveError, and stays in memory.
func TestWarmUpCountsSaveErrors(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, `[{"lat":"49.59380","lon":"8.15052"}]`)
	}))
	defer server.Close()
	cfg := validGeocoderConfig()
	cfg.BaseURL = server.URL // send to the fake server, never the real Nominatim
	cfg.Client = server.Client()
	cfg.MinInterval = 0                                                    // no rate-limit wait in tests
	cfg.CachePath = filepath.Join(t.TempDir(), "missing", "geocache.json") // the folder does not exist, so every save fails
	g, err := NewGeocoder(cfg, nil)
	if err != nil {
		t.Fatalf("NewGeocoder() error = %v", err)
	}

	report := g.WarmUp(context.Background(), []string{"mainz-germany"})

	wantReport := WarmUpReport{Found: 1, SaveErrors: 1}
	if report != wantReport {
		t.Errorf("WarmUp() = %+v, want %+v", report, wantReport)
	}

	got, err := g.Locate(context.Background(), "mainz-germany")
	if err != nil {
		t.Fatalf("Locate() error = %v, want nil", err)
	}
	want := Coordinates{Lat: 49.5938, Lon: 8.15052}
	if got != want {
		t.Errorf("Locate() = %v, want %v", got, want)
	}
	if hits.Load() != 1 {
		t.Errorf("server hits = %d, want 1", hits.Load())
	}
}
