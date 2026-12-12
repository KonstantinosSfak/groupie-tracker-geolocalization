# Geolocalization — PRD

Extends the existing Groupie Tracker (baseline: [README](../../README.md), [PRD](../PRD.md)). Subject wins on new requirements; conflicts with existing docs → [notes.md §Open Questions](notes.md#open-questions).

## Overview
- **Goal (Subject):** map the concert locations of an artist/band chosen by the visitor. Convert each address (e.g. `Germany Mainz`) into coordinates with **geocoding** and place markers on a map.
- **Bonus (Audit, General):** connect the markers with lines in historical (date) order to show the path.
- **Where (Policy):** on the existing artist page `GET /artists/{id}`. The audit's "input Queen" = search "Queen" on `/`, then open the Queen card.
- **Design (decided 2026-11-18):** Nominatim geocoding in Go, a background warm-up that geocodes every location once, a `geocache.json` file so restarts are instant, visitors' locations geocoded first, retry with the place alone, Leaflet map with styled pins, one coloured leg per move with a midpoint arrow, zoom.
- **Non-goals:** hardcoded coordinate tables (not geocoding), API keys, changing search/filters, changing `base.html`/`home.html`.

## How to run
```sh
go run ./cmd/groupie-tracker
```
Open `http://localhost:8080`, search an artist, open its page. Needs internet for the Groupie API, Nominatim, Leaflet and map tiles. First start ever: the site works at once; the warm-up finishes in about 3–4 minutes (193 locations, 1 request/s).

## Input / output
| Item | Spec | Source |
|---|---|---|
| Input | Artist chosen by the visitor (existing search + card link) | Subject |
| Address → coordinates | Geocoding of each concert location (Nominatim, server-side Go) | Subject, Audit / Policy (service) |
| Map | Leaflet + OpenStreetMap tiles in the browser, attribution `© OpenStreetMap contributors` | Subject (free choice) / Policy |
| Markers | One styled pin per distinct location (the logo's teardrop in accent `#e07bff`) showing the **same number as its "Every stop" card**. **Hover** (mouse): small label with the location name. **Click**: popup with `Stop <n>`, the location and all its dates (D15) | Subject / Policy (style, popup, hover) |
| Path | One line per **leg** (move between two different consecutive locations), in date order; each leg a colour from a fixed 8-colour palette used in order, so **two consecutive legs never share a colour**; an arrow at the leg's midpoint pointing to the next stop | Audit (bonus) / Policy (style) |
| Look | Matches the existing site: dark tiles, site colours and fonts, card/pill styles ([notes.md §Visual design](notes.md#visual-design-match-the-site)) | Policy (your request) |
| Legend | Under the map: `1. Nagoya → Los Angeles` … with each leg's colour | Policy |
| Zoom | Leaflet `+`/`−`, pinch, double-click, keyboard; auto-fit to all pins when done; scroll-wheel zoom only after the map is clicked; clicking an "Every stop" card scrolls down to the map, flies to that pin (zoom 8) and opens its popup | Policy |
| Every stop cards | The **existing** numbered cards stay as they are and are the list for the map (no second list). The server adds `data-location` to each card and `<time datetime="…" data-stop="n">` to each date, n = the date's position in the whole tour | Policy (your screenshot) |
| Progress | Markers appear one by one; status line counts them (exact texts in [notes.md](notes.md#parsing-and-exact-output-rules)) | Policy |
| Geocode endpoint | `GET /api/geocode?location=<relation key>` → JSON `{"location","label","lat","lon"}` | Policy |

## Invalid input / failure behavior (Policy unless noted)
| Situation | Behavior |
|---|---|
| Artist ID errors (`400`/`404`/`405`) | Unchanged existing behavior (PRD §11) |
| `/api/geocode` non-GET | `405`, `Allow: GET`, body `Method Not Allowed\n` (existing `methodNotAllowed`) |
| `location` missing, empty, or repeated | `400`, body `Bad Request\n` |
| `location` not a catalogue relation key | `404`, body `Not Found\n`; geocoder never called |
| No match for `place, country` **and** for `place` alone | `404`, body `Not Found\n`; remembered in memory until restart |
| Geocoder transport/timeout/status/JSON/invalid coordinates | `502`, body `Bad Gateway\n`; error logged; not cached (next request retries) |
| Some locations fail in the browser | Map shows the rest; status line names the missing ones; page stays `200` |
| Leaflet unavailable / JavaScript off | Existing "Every stop" cards still rendered; map area shows a fixed message |
| Artist with no concerts | Existing empty state; no map section |
| `geocache.json` missing | Normal: warm-up geocodes everything |
| `geocache.json` unreadable or invalid JSON | Log `ignoring geocache.json: <error>`, start with an empty cache; server still starts |
| Nominatim down during warm-up | Warm-up counts failures and finishes; visitors' requests retry those keys |
| Ctrl-C during warm-up | Warm-up stops; file keeps every result saved so far (valid JSON) |
Website errors are handled (Subject): no crash, no panic, no internal details in responses.

## Files (new / changed only)
```text
cmd/groupie-tracker/main.go         changed: load cache file, build Geocoder, start/stop warm-up, pass to NewHandler
internal/groupie/geocoder.go        new: key → coordinates via Nominatim, retry, priority, rate limit, cache, warm-up
internal/groupie/geocache.go        new: LoadGeocache / saveGeocache (temp file + rename)
internal/groupie/geocoder_test.go   new: httptest.Server tests, never the live service
internal/groupie/geocache_test.go   new: file load/save tests in t.TempDir()
internal/web/geocode.go             new: GET /api/geocode handler
internal/web/geocode_test.go        new: fake Locator + fake catalogue
internal/web/artist.go              changed: prepare chronological tour stops
internal/web/artist_page_test.go    changed: stop order, ties, labels, map markup
internal/web/foundation.go          changed: NewHandler takes a Locator, registers route
internal/web/router_test.go         changed: new NewHandler argument
internal/web/foundation_test.go     changed: new NewHandler argument
web/templates/artist.html           changed: Tour map section, legend, status, Leaflet tags; data-* on existing cards
web/static/js/map.js                new: fetch coordinates, pins, legs, arrows, legend, zoom
web/static/css/artist.css           changed: map, pin, popup, legend styles; clickable-card hover
internal/web/middleware_security.go changed: Referrer-Policy strict-origin-when-cross-origin (D11)
internal/web/middleware_security_test.go changed: expect the new value
.gitignore                          changed: add geocache.json (D14)
```
- `geocoder.go` must not: know about HTTP handlers, templates, labels for display, or the catalogue type.
- `geocode.go` must not: build Nominatim URLs or decode Nominatim JSON.
- `artist.go` must not: geocode or call any external service.
- `map.js` must not: call Nominatim directly (only `/api/geocode`).
- No new Go package (PRD §6.1); outbound API code lives in `internal/groupie`.

## Requirements
**Functional**
- F1 (Subject, Audit): every concert location of the artist is geocoded and shown as a marker.
- F2 (Audit): every location listed in the audit for Queen, ACDC, Imagine Dragons, Guns N' Roses, Post Malone and Red Hot Chili Peppers has a marker ([golden_tests.md](golden_tests.md)).
- F3 (Audit bonus): legs connect stops in date order; ties (same date) ordered by relation key (Policy).
- F4 (Policy): leg colours, midpoint arrows and legend as in Input/output; consecutive stops at the same location draw no leg.
- F5 (Policy): legs crossing the Pacific take the short way (no line across the whole world).
- F6 (Audit, Basic): the page says in one sentence what the map shows and how to zoom.
- F7 (Policy): background warm-up at startup; listener never waits for it.
- F8 (Policy): visitor requests go before warm-up requests.
- F9 (Policy): query `place, country`; if no match, retry `place` alone.
- F10 (Policy): found coordinates saved to `geocache.json` after each new result and loaded at startup.

**Technical**
- Backend Go, standard library only (Subject, Audit). Go 1.27.1 (existing `go.mod`).
- Leaflet **1.9.4** from cdnjs with `integrity` + `crossorigin` (D12); a browser JS library, not a Go package (notes.md Policy default 3). Loaded only from `artist.html`.
- OSM tiles (external rules, checked 2026-11-18): exactly `https://tile.openstreetmap.org/{z}/{x}/{y}.png`; browsers must send a Referer, so the site's `Referrer-Policy` becomes `strict-origin-when-cross-origin` (D11); attribution visible bottom-right; no tile prefetching beyond the view.
- Nominatim usage rules (external, checked 2026-11-18): ≤ 1 request/second, identifying `User-Agent`, results cached on our side, one-time bulk only single-threaded from one machine, no autocomplete. Every call (warm-up, visitor, retry) shares one slot, ≥ 1 s apart.
- Geocode HTTP client timeout 5 s (Policy); contexts cancel waiting and calls.
- `gofmt`, `go vet`, `go test ./...`, `go test -race ./...` clean (existing PRD §15.7).
- Comments explain contracts and why (rate limit, priority, cache file, wrapping, ordering).

## Edge cases
- Revisits: `new_york-usa` twice in a row for ACDC → no leg, no arrow for that step; Imagine Dragons returns to Las Vegas, California, Riyadh → each return is a new leg; its two Mexico City dates in a row draw no leg.
- Same-date stops: Imagine Dragons `22-09-2018` del_mar-usa and las_vegas-usa → del_mar first.
- Pacific crossings: Queen Nagoya → Los Angeles and North Carolina → Saitama.
- Region-level keys (`california-usa`, `georgia-usa`, …) → the geocoder's region result.
- API data errors `toronto-usa`, `montreal-usa` → geocoder's result for that text (decided).
- Close pins (Nagoya, Osaka, Saitama) overlap when zoomed out → zoom or click their card.
- Visitor opens a big artist during warm-up → about 1 s per uncached location, markers appear one by one.

## Acceptance / definition of done
- Every row in [golden_tests.md](golden_tests.md) passes, including every Audit row; existing pages unchanged (R rows).
- Geocoding visibly used: delete `geocache.json`, restart, log shows the warm-up; no coordinate table in code.
- Audit bonuses: path in date order; clear on-page instructions; README `## Geolocalization` updated.
- You can explain geocoding, the rate limit, priority, the cache locking, the safe file write, the goroutine's shutdown and the ordering rule.

## Milestones
1. Geocoder: one search with tests. 2. Retry, cache, rate limit, priority. 3. Cache file. 4. Warm-up + wiring + `/api/geocode`. 5. Tour stops on the page. 6. `map.js` pins + progress. 7. Legs, arrows, legend, zoom. 8. Failure paths. 9. Audit walk-through + README.
