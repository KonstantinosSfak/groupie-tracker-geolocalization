# Geolocalization — Architecture

## Components
| Component | Owner file | Responsibility |
|---|---|---|
| Geocoder | `internal/groupie/geocoder.go` | Key → `Coordinates`: queries (`place, country`, then `place`), one Nominatim call at a time ≥ 1 s apart, visitor priority, in-memory cache, warm-up |
| Cache file | `internal/groupie/geocache.go` | Load `geocache.json` at startup; save after each new result (temp file + rename) |
| Tour order | `internal/web/artist.go` | Give every concert date its position in the whole tour (`Stop`) and every card its `LocationKey`, inside the existing card page data |
| Geocode endpoint | `internal/web/geocode.go` | Validate `location`, check it is a catalogue key, call `Locator`, map errors to status, write JSON |
| Wiring | `cmd/groupie-tracker/main.go`, `internal/web/foundation.go` | Load cache, build geocoder, start warm-up goroutine, wait for it on shutdown, register route |
| Map view | `artist.html`, `web/static/js/map.js`, `artist.css` | Tour map section (server), pins, popups, legs, arrows, legend, zoom, status line (browser); reads the existing "Every stop" cards |

## Data flow
```text
startup (main.go)
  LoadCatalogue (unchanged) -> LoadGeocache("geocache.json") -> NewGeocoder(cfg, cached)
  -> NewHandler(..., geocoder, ...) -> go WarmUp(ctx, FilterOptions().Locations) -> ListenAndServe
warm-up goroutine (per key, in order)
  cached? skip | wait while a visitor is waiting | Locate -> save file
GET /artists/{id}
  artistHandler -> FindArtist -> prepareArtistPage (+ tourOrder) -> artist.html (Tour map section + existing cards with data-*)
browser map.js
  .concert-card[data-location] (card n = pin n) -> for each card key, one at a time:
    GET /api/geocode?location=<key>
      geocodeHandler -> key in FilterOptions().Locations? -> Geocoder.Locate(r.Context(), key)
        found/missing cache hit -> return
        else visitors++ -> for q in ["los angeles, usa", "los angeles"]: search(q) (slot + 1 s gap)
             -> first match -> cache + save file
      <- 200 {"location","label","lat","lon"}   (label = locationLabel(key))
    add pin (if new key), update status line
  after last key: all <time data-stop> sorted by data-stop -> unwrap longitudes -> one polyline per leg (colour i) -> arrow at projected midpoint
  -> legend -> fitBounds -> status line
```

## Error flow
- `search` returns `ErrLocationNotFound` (empty array) or a wrapped error (transport, timeout/cancel, status, body, JSON, invalid lat/lon).
- `Locate`: not-found on query 1 → try query 2; any other error → return it immediately. Both not found → remember key as missing, return `ErrLocationNotFound`.
- `geocodeHandler`: `ErrLocationNotFound` → `404`; other error → log + `502`. Never shows upstream bodies.
- `WarmUp`: never stops on errors; counts them in `WarmUpReport`; returns early only on `ctx.Done()`.
- Save failure: the coordinates are still returned and kept in memory; warm-up counts it in `WarmUpReport.SaveErrors`; the visitor path ignores it (Policy: a cache-file problem never breaks a page).
- `map.js` treats any non-200 as "not placed" for that key and continues.

## Design rules
- Entry point stays small: `main.go` adds constants, cache loading, one constructor, one goroutine, one wait.
- Outbound HTTP stays in `internal/groupie`; status codes and JSON in `internal/web` (existing PRD §6.2).
- Display labels come from existing `locationLabel(key)`; geocoder queries come from existing `splitLocationKey` + `spaced`.
- Shared mutable state lives only inside `Geocoder`, guarded; the catalogue stays immutable.
- One goroutine added (warm-up), owned by `main.go`, stopped by the signal context and waited for before exit.

## Types and signatures (planned)
```go
// internal/groupie/geocoder.go
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}
var ErrLocationNotFound = errors.New("location not found")
type GeocoderConfig struct {
	Client      *http.Client
	BaseURL     string        // https://nominatim.openstreetmap.org
	UserAgent   string
	MinInterval time.Duration // 1 s
	CachePath   string        // geocache.json; "" = don't save
}
type Geocoder struct {
	cfg      GeocoderConfig
	slot     chan struct{}  // capacity 1: one outbound call at a time
	last     time.Time      // time of last call; only touched while holding slot
	visitors atomic.Int32   // visitor Locate calls in progress; warm-up waits while > 0
	mu       sync.RWMutex   // guards found and missing
	found    map[string]Coordinates
	missing  map[string]bool // no match this run; not saved
	// no saveMu: saves happen inside the slot, so they never overlap (notes.md §File)
}
type WarmUpReport struct{ Cached, Found, NotFound, Failed, SaveErrors int }
func NewGeocoder(cfg GeocoderConfig, cached map[string]Coordinates) (*Geocoder, error)
func (g *Geocoder) Locate(ctx context.Context, key string) (Coordinates, error) // visitor path
func (g *Geocoder) WarmUp(ctx context.Context, keys []string) WarmUpReport
func geocodeQueries(key string) []string // "los_angeles-usa" -> ["los angeles, usa", "los angeles"]
func (g *Geocoder) search(ctx context.Context, query string) (Coordinates, error) // one call

// internal/groupie/geocache.go
func LoadGeocache(path string) (map[string]Coordinates, error) // missing file -> empty map, nil
func saveGeocache(path string, found map[string]Coordinates) error // temp file in same dir + os.Rename

// internal/web/geocode.go
type Locator interface {
	Locate(ctx context.Context, key string) (groupie.Coordinates, error)
}
type LocationLister interface{ FilterOptions() groupie.FilterOptions }
type geocodeResponse struct {
	Location string  `json:"location"`
	Label    string  `json:"label"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}
func NewGeocodeHandler(locations LocationLister, locator Locator, logger *log.Logger) (http.Handler, error)

// internal/web/artist.go
// existing: type concertPageData struct{ Location string; Dates []string }  ->  changes to:
type concertPageData struct {
	Location    string        // "Nagoya, Japan" (unchanged)
	LocationKey string        // "nagoya-japan" -> data-location
	Dates       []concertDate // was []string
}
type concertDate struct {
	Text     string // "Jan 30, 2019" (unchanged display)
	DateTime string // "2019-01-30" -> <time datetime>
	Stop     int    // 1-based position in the whole tour -> data-stop
}
func tourOrder(concerts []groupie.ConcertGroup) [][]int // stop number per [group][date]; sort by date, ties by key
```
`Locate` and the warm-up share a private `locate(ctx, key, visitor bool)`; only the visitor path touches `visitors`.

## Fits into the existing code
**New files:** `internal/groupie/geocoder.go`, `geocache.go`, their `_test.go`; `internal/web/geocode.go`, `geocode_test.go`; `web/static/js/map.js`.

**Existing files to change**
| File | Change | Why | Original owner |
|---|---|---|---|
| `internal/web/foundation.go` | `NewHandler(templates *Templates, catalogue Catalogue, locator Locator, staticDir string, logger *log.Logger)`; nil-check `locator`; `mux.Handle("/api/geocode", geocode)` | Route behind the existing middleware chain | Spiros |
| `cmd/groupie-tracker/main.go` | Constants (Nominatim URL, 5 s timeout, 1 s interval, User-Agent, `geocache.json`); `LoadGeocache`; `NewGeocoder`; `go WarmUp(ctx, ...)` + log report; after `server.Shutdown`, wait for warm-up | Dependency construction and lifecycle live here | Spiros |
| `internal/web/router_test.go`, `foundation_test.go` | Pass a fake `Locator` to `NewHandler` | Signature change only | Spiros |
| `internal/web/templates_test.go` | The artist render data gives each date as `{"Text": …}` instead of a string | `artist.html` now prints `{{.Text}}` of each `concertDate` (step 11); one line | skourou |
| `internal/web/middleware_security.go`, `middleware_security_test.go` | `Referrer-Policy` value `no-referrer` → `strict-origin-when-cross-origin`; test expects the new value | OSM tile policy forbids `no-referrer`; other sites still see only the origin, never paths or searches (D11) | Kostis (you) |
| `web/static/js/filters.js`, `suggestions.js`, `image-fallback.js` | JSDoc block (`/** … */`, `@param` / `@returns`) above each function; the existing `//` explanations moved into it. Comments only, no code change; `suggestions.js` keeps its CRLF line endings | Kostis asked (2026-12-10) for JSDoc in every JS file of the repo, to match `map.js` | skourou, akasapid |
| `internal/web/artist.go`, `artist_page_test.go` | `concertPageData` gains `LocationKey`, `Dates` becomes `[]concertDate`; `prepareArtistPage` fills them via `tourOrder`; update existing assertions on `Dates` | Map needs keys and tour order from the existing cards | Kostis (you) |
| `web/templates/artist.html` | New `map-section` after the "Every stop" section (last section before the footer), heading `Tour map`: intro sentence, `#concert-map`, `#tour-legs`, `#map-status`, `<noscript>`, Leaflet CSS/JS, `map.js`. Existing cards: add `data-location="{{.LocationKey}}"`; dates render `<time datetime="{{.DateTime}}" data-stop="{{.Stop}}">{{.Text}}</time>` (visible text unchanged) | Display | Kostis |
| `web/static/css/artist.css` | All map styles, reusing `common.css` tokens ([notes.md §Visual design](notes.md#visual-design-match-the-site)) | Display matches the site | Kostis |
| `.gitignore` | `geocache.json` (not `CLAUDE.md`) | Generated file (D14) | shared |

**Reused existing code (real signatures)**
- `func (c *Catalogue) FindArtist(id int) (Artist, bool)`; `Artist.Concerts []ConcertGroup` sorted by earliest date; each `Dates []time.Time` sorted.
- `func (c *Catalogue) FilterOptions() FilterOptions`; `FilterOptions.Locations []string` = all distinct keys (warm-up list and endpoint check).
- `func splitLocationKey(key string) (place, country string)`, `func spaced(value string) string` (`internal/groupie/discovery.go`).
- `func locationLabel(key string) string` (`internal/web/foundation.go`).
- `func methodNotAllowed(w http.ResponseWriter)` (`foundation.go`).
- `func prepareArtistPage(artist groupie.Artist) artistPageData`; `type Catalogue interface` (`catalogue.go`) already has `FilterOptions()`.
- Middleware order `requestLogging(securityHeaders(recoverPanics(mux, ...)))` unchanged.

**Must not change**
- Existing routes, status codes, `base.html`, `home.html`, `catalogue.go` interfaces, existing page-data fields other than `concertPageData` above; the cards' look, numbering and text stay exactly as now.
- Startup invariant: no listener without a complete catalogue. Warm-up starts after it and never blocks listening.
- Security headers other than `Referrer-Policy` (`X-Content-Type-Options`, `X-Frame-Options` unchanged).

Earlier stages were team work: don't refactor teammates' code beyond the lines above.
