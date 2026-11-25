# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 7 — cache file: `LoadGeocache`, `saveGeocache` (temp file + rename), preload in `NewGeocoder`, save after each new result ([workflow.md](workflow.md)); files `geocache.go`, `geocache_test.go`, `geocoder.go`; tests G-U16…G-U19
- Status: not started. Step 6 is done (see **Done**). Current shape of `Locate`: check board (`found`/`missing` under `RLock`) → enter slot (`select` with `ctx.Done()`) → check board again → for each query `search` (gap wait `select` on `time.After`/`ctx.Done()`, `g.last = time.Now()` after `Do`) → write `found` / `missing`. The shared private `locate(ctx, key, visitor bool)` comes with the warm-up in step 8
- Next action: read workflow step 7 + golden tests G-U16…G-U19; idea first (what the cache file is for, why temp file + `os.Rename`, why a bad file is ignored, never fatal)
- Thinking about (open from step 6): why worker 1 must not hold `g.mu` while calling Nominatim (a visitor whose key is already on the board would be blocked behind a 1 s request)
- Teaching style (Kostis asked 2026-11-25): one idea per message, plain words first, one easy question at a time, tiny runnable demos (scratch, not in the repo)
- Checks at last stop (2026-11-25): `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
- 2026-11-24 Step 4 — `search` (one request, status, decode, `[]` → `ErrLocationNotFound`, ParseFloat + NaN-safe range check); `TestSearchReturnsCoordinates` (G-U1 result, G-U2 request) + `TestSearchFailures` (7 cases: `[]`, G-U5, G-U6, G-U7 incl. NaN) green; mutation check done (both sabotages caught); gofmt/vet/test/race green
- 2026-11-24 Step 5 — `geocodeQueries` (place+country then place alone; one query without a country) + `Locate` retry loop (next query only on `ErrLocationNotFound`, other errors returned unchanged); `TestGeocodeQueries` (4 keys) + `TestLocate` (G-U1, G-U3, G-U4, G-U15, G-U5 via Locate; checks query order/count) green; gofmt/vet/test/race green
- 2026-11-25 Step 6 — found/missing cache under `sync.RWMutex` (G-U8, G-U9; upstream errors never remembered, G-U10 + sabotage); slot `chan struct{}` (cap 1) held in `Locate` per key, cache re-checked after getting it (G-U13: 10 goroutines → 1 hit); gap `MinInterval - time.Since(g.last)` in `search` before every request incl. retries, `g.last` set right after `Do` (G-U11 + sabotage); both waits are `select` with `ctx.Done()` → `ctx.Err()` (G-U12, plus an elapsed < MinInterval/2 check, because the error and hit checks alone passed with `time.Sleep`); doc comments updated; gofmt/vet/test/race green
