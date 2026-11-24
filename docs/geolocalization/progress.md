# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 6 — found/missing cache (RWMutex), slot + ≥ `MinInterval` gap, context cancel while waiting ([workflow.md](workflow.md))
- Status: step 5 done; no step 6 code yet. `Locate` is still the plain retry loop (no cache, no rate limit); the shared private `locate(ctx, key, visitor bool)` comes with the warm-up in step 8
- Next action: read G-U8…G-U13 in golden_tests.md; start with the found cache (second `Locate` of the same key → no request)
- Checks at last stop: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
- 2026-11-24 Step 4 — `search` (one request, status, decode, `[]` → `ErrLocationNotFound`, ParseFloat + NaN-safe range check); `TestSearchReturnsCoordinates` (G-U1 result, G-U2 request) + `TestSearchFailures` (7 cases: `[]`, G-U5, G-U6, G-U7 incl. NaN) green; mutation check done (both sabotages caught); gofmt/vet/test/race green
- 2026-11-24 Step 5 — `geocodeQueries` (place+country then place alone; one query without a country) + `Locate` retry loop (next query only on `ErrLocationNotFound`, other errors returned unchanged); `TestGeocodeQueries` (4 keys) + `TestLocate` (G-U1, G-U3, G-U4, G-U15, G-U5 via Locate; checks query order/count) green; gofmt/vet/test/race green
