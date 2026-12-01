package groupie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// GeocoderConfig holds the settings a Geocoder needs. NewGeocoder rejects a
// nil Client, an empty BaseURL or UserAgent, and a negative MinInterval.
type GeocoderConfig struct {
	Client *http.Client
	// BaseURL is the geocoding service root (Nominatim in production);
	// tests point it at a local fake server so they never call the real one.
	BaseURL string
	// UserAgent is sent with every request; Nominatim's usage policy
	// requires an identifying value.
	UserAgent string
	// MinInterval is the minimum gap between two outbound requests, shared
	// by warm-up, visitors and retries. Zero means no wait.
	MinInterval time.Duration
	CachePath   string // geocache.json; "" = don't save
}

// Coordinates is a point on the map in decimal degrees. The JSON names are
// the ones stored in geocache.json.
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// ErrLocationNotFound means the geocoding service answered but had no match.
// It is not returned when the service itself fails, so callers can tell a
// missing place (404) from an upstream problem (502) with errors.Is.
var ErrLocationNotFound = errors.New("location not found")

// Geocoder turns catalogue location keys into Coordinates. Create it with
// NewGeocoder; the zero value is not usable.
type Geocoder struct {
	cfg  GeocoderConfig
	slot chan struct{} // capacity 1: one outbound call at a time
	last time.Time     // time of last call; only touched while holding slot

	mu       sync.RWMutex           // guards found and missing
	found    map[string]Coordinates // own copy; never shared with the caller
	missing  map[string]bool        // keys with no match this run; never saved to the cache file
	visitors atomic.Int32           // visitor lookups in progress; the warm-up waits while it is above 0
}

// WarmUpReport sums up one WarmUp run. Each key adds 1 to exactly one of
// Cached, Found, NotFound or Failed, so they add up to the number of keys.
// SaveErrors is counted separately, because a key can be Found and still fail
// to be written to the cache file.
type WarmUpReport struct {
	Cached,
	Found,
	NotFound,
	Failed,
	SaveErrors int
}

// NewGeocoder validates cfg and returns a Geocoder preloaded with cached.
// cached is copied, so the caller's map is never changed and a nil map is
// fine. An invalid cfg returns an error instead of a Geocoder that would fail
// later on its first request.
func NewGeocoder(cfg GeocoderConfig, cached map[string]Coordinates) (*Geocoder, error) {
	if cfg.Client == nil {
		return nil, errors.New("geocoder: nil client")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("geocoder: empty BaseURL")
	}
	if cfg.UserAgent == "" {
		return nil, errors.New("geocoder: empty user agent")
	}
	if cfg.MinInterval < 0 {
		return nil, errors.New("geocoder: negative interval")
	}
	slot := make(chan struct{}, 1)
	found := make(map[string]Coordinates)
	missing := make(map[string]bool)

	for key, value := range cached {
		found[key] = value
	}

	return &Geocoder{cfg: cfg, found: found, missing: missing, slot: slot}, nil
}

// nominatimResult is one element of Nominatim's jsonv2 search array. lat and
// lon arrive as JSON strings, so they are parsed and range-checked in search;
// every other field of the response is ignored.
type nominatimResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

// search sends exactly one geocoding request for query and returns the first
// result. An empty array means the service answered with no match and returns
// ErrLocationNotFound; every other failure (transport, non-2xx status, bad
// JSON, unparsable or out-of-range lat/lon) returns a different error, so the
// caller retries only on a real "not found" and never on an upstream problem.
//
// It first waits until MinInterval has passed since the last request; a
// canceled ctx stops that wait and returns ctx.Err(). The caller must hold the
// slot, because search reads and writes g.last.
func (g *Geocoder) search(ctx context.Context, query string) (Coordinates, error) {
	wait := g.cfg.MinInterval - time.Since(g.last)

	if wait > 0 {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return Coordinates{}, ctx.Err()
		}
	}

	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "jsonv2")
	params.Set("limit", "1")
	endpoint := g.cfg.BaseURL + "/search?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)

	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: unable to create request: %w", err)
	}

	req.Header.Set("User-Agent", g.cfg.UserAgent)

	resp, err := g.cfg.Client.Do(req)
	g.last = time.Now() // set before the error check: a failed request still counts against the rate limit

	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: could not execute the request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Coordinates{}, fmt.Errorf("geocoder: unexpected HTTP status %d", resp.StatusCode)
	}

	var results []nominatimResult

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: unable to read body: %w", err)
	}

	err = json.Unmarshal(data, &results)
	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: unable to unmarshal JSON: %w", err)
	}

	if len(results) == 0 {
		return Coordinates{}, ErrLocationNotFound
	}
	lat, err := strconv.ParseFloat(results[0].Lat, 64)

	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: invalid lat %q: %w", results[0].Lat, err)
	}

	// Written as "inside the range" so NaN (every comparison false) is rejected.
	if !(lat >= -90 && lat <= 90) {
		return Coordinates{}, fmt.Errorf("geocoder: lat %v out of range", lat)
	}

	lon, err := strconv.ParseFloat(results[0].Lon, 64)

	if err != nil {
		return Coordinates{}, fmt.Errorf("geocoder: invalid lon %q: %w", results[0].Lon, err)
	}

	if !(lon >= -180 && lon <= 180) {
		return Coordinates{}, fmt.Errorf("geocoder: lon %v out of range", lon)
	}

	return Coordinates{Lat: lat, Lon: lon}, nil
}

// geocodeQueries turns a catalogue key into the queries Locate tries in order:
// "place, country" first, then the place alone (D3) for when the specific
// form has no match. A key without a country yields one query, because a
// second identical query would only spend another rate-limited request.
func geocodeQueries(key string) []string {
	place, country := splitLocationKey(key)
	place = spaced(place)
	country = spaced(country)

	if country == "" {
		return []string{place}
	}

	return []string{place + ", " + country, place}
}

// locate returns the coordinates of a catalogue location key such as
// "los_angeles-usa". visitor is true for a page request (Locate) and false
// for the warm-up (WarmUp). It tries the queries from geocodeQueries in order and
// moves to the next one only when the service says "no match"; any other
// failure is returned unchanged at once, so an upstream outage is never
// reported as ErrLocationNotFound. ErrLocationNotFound means every query had
// no match.
//
// A found result is remembered under key, so a later call for the same key
// returns it without a request. A key where every query had no match is
// remembered as missing for this run, so it also costs no further requests.
// Any other failure (status, transport, bad body) is never remembered, so the
// key is tried again on the next call. The lock is never held during a
// request, so a slow lookup does not block cached ones.
//
// When CachePath is set, each new found result is also saved to the cache
// file (see saveGeocache). A save failure never turns into an error: the
// result is still returned and kept in memory, and the bool result is true
// so the warm-up can count it (Locate ignores it).
//
// Only one key is looked up at a time (the slot). The cache is checked again
// after getting the slot, so concurrent callers for the same key send one
// request. A canceled ctx stops the wait for the slot or the gap and returns
// ctx.Err().
func (g *Geocoder) locate(ctx context.Context, key string, visitor bool) (Coordinates, bool, error) {
	if visitor {
		g.visitors.Add(1)
		defer g.visitors.Add(-1)
	}

	g.mu.RLock()
	c, ok := g.found[key]
	notFound := g.missing[key]
	g.mu.RUnlock()

	if ok {
		return c, false, nil
	}

	if notFound {
		return Coordinates{}, false, ErrLocationNotFound
	}

	select {
	case g.slot <- struct{}{}:
		// the booth was free first → we're inside now
	case <-ctx.Done():
		// the visitor left first → give up
		return Coordinates{}, false, ctx.Err()
	}

	defer func() { <-g.slot }()

	g.mu.RLock()
	c, ok = g.found[key]
	notFound = g.missing[key]
	g.mu.RUnlock()

	if ok {
		return c, false, nil
	}

	if notFound {
		return Coordinates{}, false, ErrLocationNotFound
	}

	for _, query := range geocodeQueries(key) {
		coords, err := g.search(ctx, query)
		if err == nil {
			g.mu.Lock()
			g.found[key] = coords
			snapshot := maps.Clone(g.found) // copy under the lock; the file is written without it
			g.mu.Unlock()

			if g.cfg.CachePath != "" {
				err = saveGeocache(g.cfg.CachePath, snapshot) // a save failure must not break the page: report it with the bool, never as the error
				if err != nil {
					return coords, true, nil
				}
			}
			return coords, false, nil
		}
		if !errors.Is(err, ErrLocationNotFound) {
			return Coordinates{}, false, err
		}
	}
	g.mu.Lock()
	g.missing[key] = true
	g.mu.Unlock()

	return Coordinates{}, false, ErrLocationNotFound
}

// WarmUp geocodes keys one by one in the background, so visitors later find
// them already in memory. It never stops on an error; it only counts it.
// A key already in found is counted as Cached and sends no request.
// When ctx is canceled (Ctrl-C) it returns the report so far; the key that
// was interrupted is not counted, because it did not fail.
// Visitors (Locate) have priority: before each key it waits while any visitor
// lookup is in progress.
func (g *Geocoder) WarmUp(ctx context.Context, keys []string) WarmUpReport {
	report := WarmUpReport{}
	for _, key := range keys {
		if ctx.Err() != nil {
			return report
		}
		// Visitors go first: pause before the next key while any visitor
		// lookup is in progress. A warm-up request already in flight is left
		// to finish, so a visitor waits at most one request extra.
		for g.visitors.Load() > 0 {
			select {
			case <-time.After(100 * time.Millisecond):
			case <-ctx.Done():
				return report
			}
		}
		g.mu.RLock()
		_, ok := g.found[key]
		g.mu.RUnlock()
		if ok {
			report.Cached++
			continue
		}

		_, saveFailed, err := g.locate(ctx, key, false)

		if saveFailed {
			report.SaveErrors++
		}

		if ctx.Err() != nil {
			return report
		}

		switch {
		case err == nil:
			report.Found++
		case errors.Is(err, ErrLocationNotFound):
			report.NotFound++
		default:
			report.Failed++
		}
	}
	return report
}

// Locate is the visitor path: it returns the coordinates of key (see locate)
// and always counts as a visitor, so callers outside the package cannot skip
// the visitor priority over the warm-up.
func (g *Geocoder) Locate(ctx context.Context, key string) (Coordinates, error) {
	c, _, err := g.locate(ctx, key, true)
	return c, err
}
