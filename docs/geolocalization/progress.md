# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 6 — found/missing cache (RWMutex), slot + ≥ `MinInterval` gap, context cancel while waiting ([workflow.md](workflow.md))
- Status: 6a found cache + 6b missing cache + G-U10 guard done. `mu sync.RWMutex` guards `found` and `missing` (`map[string]bool`, made in `NewGeocoder`, in memory only, never saved). `Locate` reads both maps under one `RLock` before the loop, returns early on either (`found` checked first); writes `found` on success, `missing` after the loop (only when every query had no match); upstream errors are never remembered. Tests: G-U8 `TestLocateCachesFoundResult` (1 hit), G-U9 `TestLocateCachesNotFound` (2 hits), G-U10 `TestLocateDoesNotCacheUpstreamError` (`500` then Mainz, 2 hits; passed without new code). Sabotage check: `missing` write in the upstream-error branch → only G-U10 fails (`second Locate() error = location not found`); a write in the success branch is invisible because `found` wins. No slot or gap yet; the shared private `locate(ctx, key, visitor bool)` comes with the warm-up in step 8
- Next action: G-U11 — slot + `MinInterval` gap (two keys, `MinInterval` 50 ms → second hit ≥ 50 ms after the first). Start with the idea: what is the "slot", who shares it (warm-up, visitors, retries), and when is the gap measured from. Then G-U12 (cancel while waiting), G-U13 (10 goroutines, 1 hit)
- Thinking about: why the gap must be shared by every request (Nominatim's ≤ 1 req/s is per client, not per caller), and why the lock must not be held while waiting
- Checks at last stop (2026-11-25): `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
- 2026-11-24 Step 4 — `search` (one request, status, decode, `[]` → `ErrLocationNotFound`, ParseFloat + NaN-safe range check); `TestSearchReturnsCoordinates` (G-U1 result, G-U2 request) + `TestSearchFailures` (7 cases: `[]`, G-U5, G-U6, G-U7 incl. NaN) green; mutation check done (both sabotages caught); gofmt/vet/test/race green
- 2026-11-24 Step 5 — `geocodeQueries` (place+country then place alone; one query without a country) + `Locate` retry loop (next query only on `ErrLocationNotFound`, other errors returned unchanged); `TestGeocodeQueries` (4 keys) + `TestLocate` (G-U1, G-U3, G-U4, G-U15, G-U5 via Locate; checks query order/count) green; gofmt/vet/test/race green
