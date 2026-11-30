# Progress — geolocalization

Read this first in every session. Update **Now** when a step finishes or when stopping; add one **Done** line per finished step. Then commit and push.

## Now
- Step: 8 — `WarmUp` + visitor priority (`visitors` counter) ([workflow.md](workflow.md)); files `geocoder.go`, `geocoder_test.go`; tests G-U20…G-U22; `-race` clean
- Status: not started. Step 7 is done (see **Done**). `Locate` saves a `maps.Clone` of `found` after each new result when `CachePath` is set (inside the slot, without `mu`); save errors are ignored on the visitor path for now. Step 8 adds the shared private `locate(ctx, key, visitor bool)` so the warm-up can count save errors in `WarmUpReport.SaveErrors` (architecture.md §Error flow)
- Next action: read workflow step 8, golden tests G-U20…G-U22 and notes.md §Priority / §Warm-up goroutine; idea first (what the warm-up does, why visitors go first, how the warm-up stops on Ctrl-C)
- Thinking about (open from step 7): the disk is full and `saveGeocache` fails — what does the visitor get, and is the place still on the board?
- Teaching style (Kostis asked 2026-11-25): one idea per message, plain words first, one easy question at a time, tiny runnable demos (scratch, not in the repo)
- Checks at last stop (2026-11-30): `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...` all green
- Branch: `geolocalization` (tracks `origin/geolocalization`)

## Done
- 2026-11-18 Step 1 — baseline green; branch `geolocalization` created and pushed; docs committed (`8f9223d`)
- 2026-11-18 Step 2 — Nominatim response checked (array, string lat/lon, `[]` = not found); Leaflet 1.9.4 hashes + `crossorigin` note in [notes.md](notes.md)
- 2026-11-19 Step 3 — `Coordinates`, `ErrLocationNotFound`, `GeocoderConfig`, `Geocoder`, `NewGeocoder` (validates config, copies `cached`); G-U14 table test (6 cases incl. valid and zero interval) green; gofmt/vet/test/race green
- 2026-11-24 Step 4 — `search` (one request, status, decode, `[]` → `ErrLocationNotFound`, ParseFloat + NaN-safe range check); `TestSearchReturnsCoordinates` (G-U1 result, G-U2 request) + `TestSearchFailures` (7 cases: `[]`, G-U5, G-U6, G-U7 incl. NaN) green; mutation check done (both sabotages caught); gofmt/vet/test/race green
- 2026-11-24 Step 5 — `geocodeQueries` (place+country then place alone; one query without a country) + `Locate` retry loop (next query only on `ErrLocationNotFound`, other errors returned unchanged); `TestGeocodeQueries` (4 keys) + `TestLocate` (G-U1, G-U3, G-U4, G-U15, G-U5 via Locate; checks query order/count) green; gofmt/vet/test/race green
- 2026-11-25 Step 6 — found/missing cache under `sync.RWMutex` (G-U8, G-U9; upstream errors never remembered, G-U10 + sabotage); slot `chan struct{}` (cap 1) held in `Locate` per key, cache re-checked after getting it (G-U13: 10 goroutines → 1 hit); gap `MinInterval - time.Since(g.last)` in `search` before every request incl. retries, `g.last` set right after `Do` (G-U11 + sabotage); both waits are `select` with `ctx.Done()` → `ctx.Err()` (G-U12, plus an elapsed < MinInterval/2 check, because the error and hit checks alone passed with `time.Sleep`); doc comments updated; gofmt/vet/test/race green
- 2026-11-30 Step 7 — `geocache.go`: `LoadGeocache` (missing file → empty map, nil; read/JSON errors wrapped `geocache: read|decode`) + `saveGeocache` (`json.Marshal` → `os.CreateTemp` in the same folder → write → close → `os.Rename`; `defer os.Remove(tmp.Name())` cleans up on every error and is a no-op after the rename). `Locate` saves a `maps.Clone` of `found` taken under `mu`, writes the file without `mu`, ignores save errors. No `saveMu`: the slot already serialises saves (notes.md §File + architecture.md updated 2026-11-30). Tests G-U16 `TestLoadGeocacheMissingFile`, G-U17 `TestLoadGeocacheBrokenFile` (passed without new code; sabotage: `return nil, nil` on decode error), G-U18 `TestLocateSavesCacheFile` (round trip via `LoadGeocache` + only one file in the folder), G-U19 `TestLocateUsesPreloadedCache` (0 hits; passed without new code); gofmt/vet/test/race green
