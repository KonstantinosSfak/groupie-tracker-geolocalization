# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 4 — `search`: one request ([workflow.md](workflow.md))
- Status: `search` fully written (URL via `url.Values`, request + `User-Agent`, status check, decode into `[]nominatimResult`, `[]` → `ErrLocationNotFound`, `ParseFloat` + "inside the range" check so NaN is rejected). `TestSearchReturnsCoordinates` (G-U1 result + G-U2 request) passes. Error-path tests not written yet
- Decision (2026-11-23): option (α) — step 4 tests call `g.search` directly; G-U1 moves to `Locate` in step 5. G-U7 gained a `NaN` case in golden_tests.md
- Next action: one table test for the failure paths — `[]` → `ErrLocationNotFound`; G-U5 `500` → error, not `ErrLocationNotFound`, hit count 1; G-U6 `not json`; G-U7 `abc` / `91` / `181` / `NaN`. Then step 4 is done
- Small tidy-up: remove the blank line between the NaN comment and its `if` in `search`
- Checks at last stop: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
