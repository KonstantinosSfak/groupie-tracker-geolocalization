# Geolocalization — Workflow

One step at a time. Each step adds or updates its tests. Case IDs refer to [golden_tests.md](golden_tests.md).

## Steps
| # | Goal | Files | Checkpoint |
|---|---|---|---|
| 1 | Green baseline before any change | none | `go test ./... && go vet ./... && gofmt -l .` (gofmt prints nothing) |
| 2 | Quick live check of Nominatim's response shape (policies already checked, see [notes.md §External rules](notes.md#external-rules-checked-2026-11-18)); copy the cdnjs integrity hashes for Leaflet 1.9.4 JS and CSS | none | `curl -s -A "groupie-tracker-geolocalization/1.0" "https://nominatim.openstreetmap.org/search?q=mainz,%20germany&format=jsonv2&limit=1"` shows `lat`/`lon` strings |
| 3 | `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `NewGeocoder` (validates config) | `internal/groupie/geocoder.go`, `_test.go` | G-U14 |
| 4 | `search`: one request (`q`, `format=jsonv2`, `limit=1`, `User-Agent`), status, decode, parse/validate lat/lon, `[]` → `ErrLocationNotFound` | same | G-U1, G-U2, G-U5…G-U7 |
| 5 | `geocodeQueries` + retry in `Locate` | same | G-U3, G-U4, G-U15 |
| 6 | Found/missing cache (RWMutex), slot + ≥ `MinInterval` gap, context cancel while waiting | same | G-U8…G-U13; `go test -race ./internal/groupie` |
| 7 | Cache file: `LoadGeocache`, `saveGeocache` (temp file + rename), preload in `NewGeocoder`, save after each new result | `geocache.go`, `geocache_test.go`, `geocoder.go` | G-U16…G-U19 |
| 8 | `WarmUp` + visitor priority (`visitors` counter) | `geocoder.go`, `_test.go` | G-U20…G-U23; `-race` clean |
| 9 | `GET /api/geocode` handler with fakes | `internal/web/geocode.go`, `_test.go` | G-H1…G-H9 |
| 10 | Wire: `NewHandler` gets `Locator`, route registered; update the two router tests; `main.go` loads cache, builds geocoder, starts warm-up, waits for it on shutdown; add `geocache.json` to `.gitignore` | `foundation.go`, `router_test.go`, `foundation_test.go`, `main.go`, `.gitignore` | `go test ./...`; R1…R6; M9, M10 |
| 11 | `tourOrder` + `LocationKey` + `concertDate` in the existing card page data | `internal/web/artist.go`, `artist_page_test.go` | G-P1…G-P4, G-P6 |
| 12a | `Referrer-Policy: strict-origin-when-cross-origin` (D11): one line in the security middleware + its test | `internal/web/middleware_security.go`, `middleware_security_test.go` | G-S1; R6 |
| 12 | Template (`Tour map` section after "Every stop", styled per [notes.md §Visual design](notes.md#visual-design-match-the-site)): intro sentence, map container, legend list, status line, `<noscript>`, Leaflet tags (only when concerts exist); `data-*` and `<time>` on the existing cards | `artist.html`, `artist.css` | G-P5; `/artists/1` with JS off → cards look exactly as before |
| 13 | `map.js` part 1: read the cards, distinct keys, sequential fetches, styled pins (`L.divIcon`), popups, progress status | `web/static/js/map.js`, `artist.css` | M1, M2, M11 |
| 14 | `map.js` part 2: unwrap longitudes, one coloured polyline per leg, midpoint arrows, legend | `map.js`, `artist.css` | M3, M4, M12 |
| 15 | `map.js` part 3: `fitBounds`, wheel zoom after click, card click → `scrollIntoView` the map, then `flyTo` + popup | `map.js` | M5, M6 |
| 16 | Failure paths in the browser | `map.js` | M7, M8 |
| 17 | Audit walk-through (below) | none | every Audit row ticked |
| 18 | Final checklist (below) | — | all pass |
| 19 | Update README.md `## Geolocalization` to match the real program and remove its verify note | `README.md` | commands in README run as written |

## Test commands
```sh
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
go test ./internal/groupie -run 'Geocoder|Geocache|WarmUp' -v
go test ./internal/web -run 'Geocode|TourOrder|ArtistPage' -v
```
Manual / CLI:
```sh
go run ./cmd/groupie-tracker
curl -i "http://localhost:8080/api/geocode?location=nagoya-japan"
curl -i "http://localhost:8080/api/geocode?location=nowhere-zz"
curl -i "http://localhost:8080/api/geocode"
curl -i -X POST "http://localhost:8080/api/geocode?location=nagoya-japan"
rm geocache.json
```
Unit tests never call Nominatim or the Groupie API (`httptest.Server`, fakes, `t.TempDir()`). Only step 2 and the manual checks touch live services. Deleting `geocache.json` costs about 3–4 minutes of warm-up; do it rarely.

## Audit procedure
No official comparator exists; the audit is manual in a browser.
1. Before the audit, start once so `geocache.json` exists (fast demo); keep it out of git.
2. Start the server; wait for `Groupie Tracker listening on http://localhost:8080`.
3. For each audit artist (Queen, ACDC, Imagine Dragons, Guns N' Roses, Post Malone, Red Hot Chili Peppers): search the name on `/`, open the card.
4. Check every audit location has a pin (hover/click → popup label). Compare with the A rows in golden_tests.md. Use zoom or click a card for close places.
5. Show the path: coloured legs and arrows follow the legend and the date order of the cards (bonus).
6. Allowed packages: `go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...` prints only `groupie-tracker/...`; `go.mod` has no `require`.
7. Geocoding used: stop the server, `rm geocache.json`, start again → log shows the warm-up starting from 0; open an artist → pins appear one by one; server log shows `GET /api/geocode`.
8. Crash/leak check: reloads and several tabs → no panic; `Ctrl-C` during warm-up → clean exit, `geocache.json` still valid; `go test -race ./...` passes.

**Pre-submission:** read every audit question aloud and answer it as the auditor would, with the app open (Functional, General, Basic, Social). Prepare a sentence for each Social question.

## Final review checklist
- [x] `gofmt -l .` prints nothing; `go vet ./...` clean.
- [x] `go test ./...` and `go test -race ./...` pass (all existing tests too).
- [x] Endpoint statuses and bodies exactly as in golden_tests.md.
- [x] No panics, no debug `fmt.Println`/`console.log`; warm-up logs only its start and summary lines.
- [x] No API key, no coordinate table, no live-service calls in tests.
- [x] Nominatim: ≤ 1 request/s across warm-up, visitors and retries; real `User-Agent`; map shows OSM attribution.
- [x] `geocache.json` and scratch files not committed; `git status` shows only intended files.
- [x] Existing pages unchanged (R rows).
- [x] README.md `## Geolocalization` updated to the real program; verify note removed.
