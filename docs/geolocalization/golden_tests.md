# Geolocalization — Golden tests

Sources: **Subject**, **Audit** (verbatim), **Extra** (follows from Subject/Audit or live data), **Policy** (our decision, see [notes.md §Open Questions](notes.md#open-questions)). Labels come from the existing `locationLabel`. Live data = Groupie API read on 2026-11-18; re-check before the audit.

## Subject and Audit
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Subject | Geocoding | "converting addresses (ex: Germany Mainz) into geographic coordinates (ex: 49,59380 8,15052)" | G-U1 passes (fake service returns the subject's numbers) | `internal/groupie/geocoder_test.go` |
| Subject | Backend | "The backend must be written in Go" | All server code is Go; JS only in `web/static/js/` | review |
| Subject | Errors | "You must handle website errors" | R3, G-H2…G-H9, M7, M8, M10 pass; no panic in logs | several |
| Audit | Packages | "Has the requirement for the allowed packages been respected? (Reminder for this project: only standard packages)" | `go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...` prints only `groupie-tracker/...`; `go.mod` has no `require` | manual |
| Audit | Geocoding | "Is geocoding being used to convert addresses into geographical coordinates?" | Server log shows `GET /api/geocode` per location; code has no coordinate table | manual |
| Audit | Queen | "Try to input "Queen" to see the concerts locations." north carolina usa, los angeles usa, nagoya japan, osaka japan, penrose new zealand, saitama japan, dunedin new zealand, georgia usa — "Are the markers displayed in the locations above?" | 8 markers: `North Carolina, USA`, `Los Angeles, USA`, `Nagoya, Japan`, `Osaka, Japan`, `Penrose, New Zealand`, `Saitama, Japan`, `Dunedin, New Zealand`, `Georgia, USA` | manual A1 |
| Audit | ACDC | "Try to input "ACDC" to see the concerts locations." dusseldorf germany, manchester uk, new york usa, aarhus denmark — "Are the markers displayed in the locations above?" | 4 markers: `Dusseldorf, Germany`, `Manchester, UK`, `New York, USA`, `Aarhus, Denmark` | manual A2 |
| Audit | Imagine Dragons | "Try to input "Imagine Dragons" to see the concerts locations." berlin germany, quebec canada, del mar usa, mexico city mexico, las vegas usa, lisbon portugal, monterrey mexico, new york usa, rio de janeiro brazil, riyadh saudi arabia, california usa, canton usa — "Are the markers displayed in the locations above?" | 12 markers: `Berlin, Germany`, `Quebec, Canada`, `Del Mar, USA`, `Mexico City, Mexico`, `Las Vegas, USA`, `Lisbon, Portugal`, `Monterrey, Mexico`, `New York, USA`, `Rio De Janeiro, Brazil`, `Riyadh, Saudi Arabia`, `California, USA`, `Canton, USA` | manual A3 |
| Audit | Guns N' Roses | "Try to input "Guns N' Roses" to see the concerts locations." inglewood usa, los angeles usa, madrid spain, oakland usa, berlin germany, charlotte usa, chicago usa, houston usa — "Are the markers displayed in the locations above?" | 8 markers: `Inglewood, USA`, `Los Angeles, USA`, `Madrid, Spain`, `Oakland, USA`, `Berlin, Germany`, `Charlotte, USA`, `Chicago, USA`, `Houston, USA` | manual A4 |
| Audit | Post Malone | "Try to input "Post Malone" to see the concerts locations." philadelphia usa, uniondale usa, columbia usa, hershey usa, pittsburgh usa, rosemont usa, washington usa, toronto usa, grand rapids usa, indianapolis usa, kansas city usa, montreal usa, omaha usa, st louis usa, newark usa — "Are the markers displayed in the locations above?" | 15 markers: `Philadelphia, USA`, `Uniondale, USA`, `Columbia, USA`, `Hershey, USA`, `Pittsburgh, USA`, `Rosemont, USA`, `Washington, USA`, `Toronto, USA`, `Grand Rapids, USA`, `Indianapolis, USA`, `Kansas City, USA`, `Montreal, USA`, `Omaha, USA`, `St Louis, USA`, `Newark, USA` (Toronto/Montreal: notes.md D4, Policy default 4) | manual A5 |
| Audit | Red Hot Chili Peppers | "Try to input "Red Hot Chili Peppers" to see the concerts locations." landgraaf netherlands, los angeles usa, rio de janeiro brazil, athens greece, massachusetts usa, california usa, florence italia, alabama usa — "Are the markers displayed in the locations above?" | 8 markers: `Landgraaf, Netherlands`, `Los Angeles, USA`, `Rio De Janeiro, Brazil`, `Athens, Greece`, `Massachusetts, USA`, `California, USA`, `Florence, Italy`, `Alabama, USA` (audit "italia" = API "italy", notes.md Policy default 2) | manual A6 |
| Audit | Standard | "As an auditor, is this project up to every standard? If not, why are you failing the project?(Empty Work, Incomplete Work, Invalid compilation, Cheating, Crashing, Leaks)" | `go build ./...` ok; `go test -race ./...` pass; no panic during A1–A6, M7, M8; Ctrl-C during warm-up exits cleanly (M10) | manual |
| Audit | General (bonus) | "+Does the markers connect in a historical order, using lines to see the path?" | Line visits markers in the exact order of the tour-order fixtures below | manual M3, M4 |
| Audit | Basic (bonus) | "+Does the code obey the good practices?" | Final checklist in [workflow.md](workflow.md) all ticked | review |
| Audit | Basic (bonus) | "+Are the instructions in the website clear?" | Map section shows the intro sentence from [notes.md](notes.md#parsing-and-exact-output-rules) | `artist_page_test.go` (G-P5) |
| Audit | Basic (bonus) | "+Does the project run using an API?" | Groupie API at startup + `/api/geocode` → Nominatim | manual |
| Audit | Social (bonus) | "+Did you learn anything from this project?" / "+Can it be open-sourced or be used for other sources?" / "+Would you recommend/nominate this program as an example for the rest of the school?" | Auditor opinion; prepare one sentence each | — |

## Tour-order fixtures (Extra: live data + Policy)
Command: `go run ./cmd/groupie-tracker`, search the name, open the card. Expected: the dates in the existing "Every stop" cards carry `data-stop` 1, 2, 3… in this order (`<Date> — <Label>`). The path follows the same order.

**Queen** (`/artists/1`)
```text
Jan 30, 2019 — Nagoya, Japan | Aug 20, 2019 — Los Angeles, USA | Aug 22, 2019 — Georgia, USA | Aug 23, 2019 — North Carolina, USA
Jan 26, 2020 — Saitama, Japan | Jan 28, 2020 — Osaka, Japan | Feb 7, 2020 — Penrose, New Zealand | Feb 10, 2020 — Dunedin, New Zealand
```
**ACDC** (`/artists/9`)
```text
Jun 9, 2016 — Manchester, UK | Jun 12, 2016 — Aarhus, Denmark | Jun 15, 2016 — Dusseldorf, Germany
Sep 11, 2016 — New York, USA | Sep 14, 2016 — New York, USA
```
**Imagine Dragons** (`/artists/23`)
```text
Jul 17, 2018 — Monterrey, Mexico | Sep 4, 2018 — Lisbon, Portugal | Sep 8, 2018 — Berlin, Germany | Sep 22, 2018 — Del Mar, USA
Sep 22, 2018 — Las Vegas, USA | Oct 18, 2018 — Mexico City, Mexico | Nov 17, 2018 — Mexico City, Mexico | Dec 31, 2018 — Las Vegas, USA
May 24, 2019 — California, USA | May 25, 2019 — New York, USA | May 26, 2019 — California, USA | Jul 14, 2019 — Quebec, Canada
Aug 4, 2019 — Canton, USA | Sep 7, 2019 — Riyadh, Saudi Arabia | Sep 27, 2019 — Rio De Janeiro, Brazil | Nov 22, 2019 — Riyadh, Saudi Arabia
```
**Guns N' Roses** (`/artists/34`)
```text
Mar 6, 2017 — Chicago, USA | Jun 4, 2017 — Madrid, Spain | Nov 10, 2017 — Houston, USA | Nov 21, 2017 — Oakland, USA
Nov 24, 2017 — Los Angeles, USA | Nov 25, 2017 — Inglewood, USA | Jun 3, 2018 — Berlin, Germany | Sep 25, 2019 — Charlotte, USA
```
**Post Malone** (`/artists/29`)
```text
Feb 4, 2020 — Omaha, USA | Feb 5, 2020 — Kansas City, USA | Feb 7, 2020 — St Louis, USA | Feb 9, 2020 — Indianapolis, USA
Feb 11, 2020 — Rosemont, USA | Feb 12, 2020 — Grand Rapids, USA | Feb 14, 2020 — Toronto, USA | Feb 16, 2020 — Montreal, USA
Feb 18, 2020 — Newark, USA | Feb 19, 2020 — Uniondale, USA | Feb 21, 2020 — Philadelphia, USA | Feb 22, 2020 — Hershey, USA
Feb 24, 2020 — Pittsburgh, USA | Feb 27, 2020 — Washington, USA | Feb 29, 2020 — Columbia, USA
```
**Red Hot Chili Peppers** (`/artists/42`)
```text
Sep 29, 2019 — California, USA | Oct 3, 2019 — Rio De Janeiro, Brazil | Nov 2, 2019 — Los Angeles, USA | May 15, 2020 — Alabama, USA
May 22, 2020 — Massachusetts, USA | Jun 5, 2020 — Athens, Greece | Jun 13, 2020 — Florence, Italy | Jun 19, 2020 — Landgraaf, Netherlands
```
(`|` separates entries here only to save space.)

## Legend fixtures (Policy, from the tour order above)
Expected `#tour-legs` rows, in order (`<n>. <Place> → <Place>`):

**Queen** (7 legs)
```text
1. Nagoya → Los Angeles | 2. Los Angeles → Georgia | 3. Georgia → North Carolina | 4. North Carolina → Saitama
5. Saitama → Osaka | 6. Osaka → Penrose | 7. Penrose → Dunedin
```
**ACDC** (3 legs; New York → New York draws nothing)
```text
1. Manchester → Aarhus | 2. Aarhus → Dusseldorf | 3. Dusseldorf → New York
```

## Geocoder unit tests (fake `httptest.Server`, `t.TempDir()`)
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Subject | G-U1 | `Locate(ctx, "mainz-germany")`, server returns `[{"lat":"49.59380","lon":"8.15052"}]` | `Coordinates{Lat: 49.5938, Lon: 8.15052}`, `nil` | `internal/groupie/geocoder_test.go` |
| Policy | G-U2 | Request seen by server | path `/search`; `q=mainz, germany`, `format=jsonv2`, `limit=1`; `User-Agent` = configured value | same |
| Policy | G-U3 | `penrose-new_zealand`: `[]` for `penrose, new zealand`, coordinates for `penrose` | coordinates returned; queries seen in that order; hit count `2` | same |
| Policy | G-U4 | Both queries return `[]` | `errors.Is(err, ErrLocationNotFound)`; hit count `2` | same |
| Extra | G-U5 | First query status `500` | non-nil error, not `ErrLocationNotFound`; hit count `1` (no retry) | same |
| Extra | G-U6 | Body `not json` | non-nil error | same |
| Extra | G-U7 | `[{"lat":"abc","lon":"8.1"}]`; `[{"lat":"91","lon":"8.1"}]`; `[{"lat":"0","lon":"181"}]`; `[{"lat":"NaN","lon":"8.1"}]` (ParseFloat accepts it; every NaN comparison is false) | non-nil error each | same |
| Policy | G-U8 | Same key twice | hit count `1`; equal results | same |
| Policy | G-U9 | Not-found key twice | second call `ErrLocationNotFound` with hit count still `2` | same |
| Policy | G-U10 | Same key: first `500`, then `200` | first error, second success; hit count `2` | same |
| Policy | G-U11 | Two keys, `MinInterval` 50 ms | second hit ≥ 50 ms after first | same |
| Extra | G-U12 | Context canceled while waiting for the gap | `errors.Is(err, context.Canceled)`; hit count unchanged | same |
| Extra | G-U13 | 10 goroutines `Locate` the same key | hit count `1`; `go test -race` clean | same |
| Policy | G-U14 | `NewGeocoder` with nil `Client`, empty `BaseURL`, empty `UserAgent`, or negative `MinInterval` | non-nil error each | same |
| Policy | G-U15 | Key without hyphen `mainz`, server returns `[]` | one query `mainz`; hit count `1`; `ErrLocationNotFound` | same |
| Policy | G-U16 | `LoadGeocache` on a missing path | empty map, `nil` | `internal/groupie/geocache_test.go` |
| Policy | G-U17 | `LoadGeocache` on a file containing `{oops` | non-nil error | same |
| Policy | G-U18 | After G-U1 with `CachePath` set | file decodes to `{"mainz-germany":{"lat":49.5938,"lon":8.15052}}`; no other files left in the directory | same |
| Policy | G-U19 | `NewGeocoder` preloaded with `mainz-germany`, then `Locate` it | coordinates returned; hit count `0` | same |
| Policy | G-U20 | `WarmUp` on `[a, b, c]`, `a` preloaded, server finds `b` and `c` | `WarmUpReport{Cached: 1, Found: 2, NotFound: 0, Failed: 0, SaveErrors: 0}`; hit count `2` | `geocoder_test.go` |
| Extra | G-U21 | `WarmUp` with a context canceled after the first hit | returns within 1 s; report `Found: 1`; no goroutine left running | same |
| Policy (design test) | G-U22 | Visitor `v1` holds the slot (the fake server holds its request); `WarmUp` on `[a]` starts; then visitor `v2` arrives and waits for the slot (visitor count `2`); then `v1` is released | hit order `v1`, `v2`, `a`: the warm-up does not queue for the slot while a visitor is in progress, so `v2` goes first; report `Found: 1`; hit count `3`. Without the visitor wait the order is `v1`, `a`, `v2` (checked 2026-12-01: 50/50 runs fail without it, 50/50 pass with it). (Changed 2026-12-01: two earlier wordings passed with the slot alone, because a channel hands a freed slot to the sender already waiting, so they did not test the priority.) | same |
| Policy | G-U23 | `WarmUp` on `[a]` with `CachePath` in a folder that does not exist (`<t.TempDir()>/missing/geocache.json`); server finds `a` | `WarmUpReport{Found: 1, SaveErrors: 1}`; a later `Locate(a)` returns the coordinates with hit count still `1` (kept in memory). (Added 2026-12-01: no other case had `SaveErrors` above 0.) | same |

## Endpoint tests (Policy, fake `Locator`, locations `nagoya-japan`, `los_angeles-usa`)
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Policy | G-H1 | `GET /api/geocode?location=nagoya-japan`, fake returns `{35.1815, 136.9066}` | `200`; `Content-Type: application/json; charset=utf-8`; body `{"location":"nagoya-japan","label":"Nagoya, Japan","lat":35.1815,"lon":136.9066}`; fake received key `nagoya-japan` | `internal/web/geocode_test.go` |
| Policy | G-H2 | `GET /api/geocode` | `400`, body `Bad Request\n`; fake not called | same |
| Policy | G-H3 | `?location=` | `400`, body `Bad Request\n` | same |
| Policy | G-H4 | `?location=nagoya-japan&location=los_angeles-usa` | `400`, body `Bad Request\n` | same |
| Policy | G-H5 | `?location=nowhere-zz` | `404`, body `Not Found\n`; fake not called | same |
| Policy | G-H6 | `?location=NAGOYA-JAPAN` | `404`, body `Not Found\n` | same |
| Policy | G-H7 | Fake returns `ErrLocationNotFound` | `404`, body `Not Found\n` | same |
| Policy | G-H8 | Fake returns another error | `502`, body `Bad Gateway\n`; one log line | same |
| Policy | G-H9 | `POST /api/geocode?location=nagoya-japan` | `405`, `Allow: GET`, body `Method Not Allowed\n` | same |

## Artist page tests (Policy)
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Extra | G-P1 | `prepareArtistPage` on Queen-shaped groups | 8 cards; card 1 `LocationKey` `nagoya-japan`, `Dates[0]` = `{Text: "Jan 30, 2019", DateTime: "2019-01-30", Stop: 1}`; card n has `Stop` n | `internal/web/artist_page_test.go` |
| Extra | G-P2 | ACDC-shaped groups (`new_york-usa` two dates) | `tourOrder` gives `[[1] [2] [3] [4 5]]` | same |
| Policy | G-P3 | Two keys, same date (`las_vegas-usa`, `del_mar-usa`) | `del_mar-usa` date has the smaller `Stop` | same |
| Policy | G-P4 | Artist with no concerts | HTML has no `id="concert-map"`; existing empty state present | same |
| Policy | G-P5 | Render Queen-shaped page | HTML contains `id="concert-map"`, `id="tour-legs"`, `data-location="nagoya-japan"`, `<time datetime="2019-01-30" data-stop="1">Jan 30, 2019</time>`, the intro sentence, and the card heading `Nagoya, Japan` as before | same |
| Extra | G-P6 | Existing page values | `ShowCount` 8 for Queen; card order, `Location` labels and visible date texts unchanged (existing assertions updated only for the new `Dates` type) | same |

## Regression (Extra, existing behavior must not change)
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Extra | R1 | `GET /` | `200`, cards rendered (existing tests) | `router_test.go` |
| Extra | R2 | `GET /artists/1` | `200`; existing concert cards still present | `artist_test.go` |
| Extra | R3 | `GET /artists/abc`, `/artists/0`, `/artists/999` | `400`, `400`, `404` HTML | `artist_test.go` |
| Extra | R4 | `GET /search?q=queen` | `200` | `search_test.go` |
| Extra | R5 | `GET /api/search/suggestions?q=qu` | `200` JSON | `suggestions_test.go` |
| Extra | R6 | `GET /healthz`; any `/api/geocode` response | `200 ok\n`; geocode responses carry `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: DENY` | `router_test.go` |
| Policy | G-S1 | `securityHeaders` on any response | `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: DENY` (existing test, one value updated) | `middleware_security_test.go` |
| Policy | R7 | Groupie API startup, search, suggestions after the header change | unchanged (header affects only browsers' requests to other sites) | existing tests |


## Manual browser and server checks (Policy unless noted)
| Source | Area | Case | Expected (exact) | Test file |
|---|---|---|---|---|
| Policy | M1 | No `geocache.json`, start, open Queen within 10 s | page and "Every stop" cards at once; numbered pins drop in one by one; status counts `Placing concerts on the map… X of 8`, ends `All 8 locations placed.` | manual |
| Policy | M2 | After warm-up, open Queen | all 8 pins and legs appear in under 1 s | manual |
| Audit / Policy | M3 | Queen legs | 7 legs matching the legend fixture; leg colours are palette colours 1–7 in order (`#e07bff`, `#4fd1c5`, `#f6c35b`, `#6cb6ff`, `#ff7a85`, `#9be37a`, `#ff9bd2`); no two consecutive legs share a colour; each arrow at the middle of its leg points to the next stop | manual |
| Policy | M4 | Queen Nagoya → Los Angeles and North Carolina → Saitama | lines cross the Pacific, not Europe/Asia | manual |
| Policy | M5 | Zoom | map auto-fits all pins; `+`/`−`, double-click, pinch work; scroll wheel scrolls the page until the map is clicked, then zooms | manual |
| Policy | M6 | Click card `6 Osaka, Japan` | page scrolls to the Tour map; map flies to pin 6 (Osaka) at zoom 8 and opens its popup | manual |
| Policy | M7 | DevTools: block `/api/geocode?location=nagoya-japan`, reload Queen | status `Placed 7 of 8 locations. Not found: Nagoya, Japan.`; 7 pins; legs skip Nagoya | manual |
| Policy | M8 | Block the Leaflet script URL / disable JS | `The map could not be loaded.` / `Turn on JavaScript to see the map.`; "Every stop" cards visible as before | manual |
| Policy | M9 | Restart with `geocache.json` present | log `geocoding warm-up: 193 of 193 locations already cached`; no Nominatim calls | manual |
| Policy | M10 | Ctrl-C during warm-up | log `geocoding warm-up stopped`; process exits; `geocache.json` is valid JSON | manual |
| Policy | M13 | Imagine Dragons (14 legs) | leg 9 reuses leg 1's colour; no two consecutive legs share a colour | manual |
| Policy | M12 | Compare the map section with the rest of `/artists/1` | dark tiles; numbered pins in accent `#e07bff`, numbers match the cards; popups, zoom buttons and legend pills use the site's surface/line colours, fonts and radii; no white Leaflet defaults visible | manual |
| Policy | M11 | ACDC, click the New York pin | popup lines `Stop 4`, `New York, USA`, `Sep 11, 2016`, `Sep 14, 2016` | manual |
| Policy | M14 | Desktop: hover the Queen Osaka pin; then Tab to a pin | label `Osaka, Japan` above the pin, gone when the mouse leaves; same label on keyboard focus; on a phone, a tap opens the popup | manual |

## Audit pass criteria
Every Audit row above passes; bonus rows are optional but planned. No official comparator exists. Procedure: [workflow.md §Audit procedure](workflow.md#audit-procedure).
