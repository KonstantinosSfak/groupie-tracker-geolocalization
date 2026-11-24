# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 5 — `geocodeQueries` + retry in `Locate` ([workflow.md](workflow.md))
- Status: step 4 done; no step 5 code yet
- Carry-over from step 4 decision (α): G-U1 now calls `Locate(ctx, "mainz-germany")`; the step 4 tests keep calling `search` directly
- Next action: G-U15/G-U3/G-U4 tests, then `geocodeQueries(key)` ("los_angeles-usa" → ["los angeles, usa", "los angeles"]; reuse `splitLocationKey`/`spaced`) and the retry loop (next query only on `ErrLocationNotFound`)
- Checks at last stop: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
- 2026-11-24 Step 4 — `search` (one request, status, decode, `[]` → `ErrLocationNotFound`, ParseFloat + NaN-safe range check); `TestSearchReturnsCoordinates` (G-U1 result, G-U2 request) + `TestSearchFailures` (7 cases: `[]`, G-U5, G-U6, G-U7 incl. NaN) green; mutation check done (both sabotages caught); gofmt/vet/test/race green
