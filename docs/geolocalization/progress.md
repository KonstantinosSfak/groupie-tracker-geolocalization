# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 3 — Geocoder foundation ([workflow.md](workflow.md))
- Status: about to write the G-U14 table-driven test in `internal/groupie/geocoder_test.go`; no step 3 code written yet
- Next action: write the test (copy a good `GeocoderConfig`, break one field per case), paste it for review, then write `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder`
- Thinking about: (1) why `NewGeocoder` returns an error instead of panicking; (2) why copy the `cached` map; (3) why a config struct; (4) when the test copies a `GeocoderConfig`, is the `*http.Client` copied or shared, and does it matter?
- Checks at last stop: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
