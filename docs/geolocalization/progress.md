# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 4 — `search`: one request ([workflow.md](workflow.md))
- Status: step 3 done; no step 4 code written yet. `Geocoder` holds only `cfg` and `found`; later fields (`slot`, `last`, `visitors`, `mu`, `missing`, `saveMu`) are added in the steps that need them
- Next action: write the G-U1 test with an `httptest.Server` fake (returns the subject's Mainz numbers), then `search`
- Thinking about: (1) how a test checks the request's `q`, `format`, `limit` and `User-Agent` without the real Nominatim; (2) why lat/lon arrive as strings and what `strconv.ParseFloat` + a range check protect against; (3) why `[]` is `ErrLocationNotFound` but a `500` is not
- Checks at last stop: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
