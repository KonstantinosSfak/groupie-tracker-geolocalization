# Geolocalization — Notes

## Core idea
**Geocoding** = text address → latitude/longitude. A map library then draws a pin there.

Tiny example (Subject): `Germany Mainz` → `49,59380 8,15052`, i.e. lat ≈ 49.59, lon ≈ 8.15 (subject's numbers; the geocoder's may differ slightly).

Pipeline for one key:
```text
"penrose-new_zealand" --splitLocationKey+spaced--> ["penrose, new zealand", "penrose"]
query 1 --Nominatim--> [{"lat":"-36.91…","lon":"174.81…"}]      (if [] → query 2)
--ParseFloat + range check--> Coordinates{-36.91…, 174.81…} --cache + geocache.json--> JSON --> Leaflet pin
```
`lat` ∈ [-90, 90], `lon` ∈ [-180, 180]. Nominatim sends them as **strings** → `strconv.ParseFloat(s, 64)`.
Service choice: in a 2026-11-18 test of 14 hard audit locations, Nominatim placed all regions correctly (California, Georgia, North Carolina, …); Open-Meteo and Photon put several in the wrong place.

## Historical path (Audit bonus)
Flatten every (date, location) pair, sort by date, ties by key. A **leg** = two consecutive stops with different keys.
```text
ACDC stops: 1 Manchester  2 Aarhus  3 Dusseldorf  4 New York (Sep 11)  5 New York (Sep 14)
legs:       1 Manchester→Aarhus  2 Aarhus→Dusseldorf  3 Dusseldorf→New York   (4→5 same place: no leg)
pins: 4     colours: leg 1 violet, leg 2 teal, leg 3 amber
```
- Why flatten: a place visited again later (Imagine Dragons: Mexico City) must appear again on the path.
- **Location not found** (decided by Kostis 2026-12-10, makes M7's "legs skip Nagoya" exact): drop the stops without coordinates **first**, then build the legs. `Osaka, Nagoya (missing), Los Angeles` → one leg Osaka → Los Angeles; the path stays connected and the legend has no gaps. Not chosen: dropping only the legs that touch the missing place (leaves a hole in the path).
- **Colour of leg i** (0-based, Policy D10): `PALETTE[i % 8]`, with `PALETTE = [#e07bff violet (site accent), #4fd1c5 teal, #f6c35b amber, #6cb6ff blue, #ff7a85 coral, #9be37a green, #ff9bd2 pink, #ffa25c orange]`. Neighbours in the list are deliberately very different (warm/cool alternate), and the last (orange) differs from the first (violet), so **consecutive legs never share a colour**, even after the palette wraps (leg 9 = leg 1's colour). Order is shown by the arrows and legend numbers, not by colour. A dark halo (`--bg`) under each line keeps it readable on the tiles.
- **Arrow:** at the leg's midpoint **in screen (projected) coordinates**, rotated by `atan2(dy, dx)` of the projected end points. In Web Mercator, rotation stays correct at every zoom.
- **Pacific / date line:** Leaflet draws straight in longitude, so Nagoya (136.9) → Los Angeles (-118.2) would cross the whole world. Unwrap: for each next point, add or subtract 360 until `|lon - prevLon| ≤ 180`; use the unwrapped longitude for the pin too.

## Rate limit, priority and cache (the concurrency lesson)
- Nominatim allows ≤ 1 request/s and wants an identifying `User-Agent` (checked 2026-11-18, §External rules). Breaking this can get the IP blocked, and the audit would then fail.
- `net/http` runs handlers concurrently **and** the warm-up goroutine runs at the same time → shared state needs protection.
- **Cache:** `found` + `missing` maps under `sync.RWMutex`. Check before waiting **and again after** getting the slot (someone else may have filled it).
- **Slot:** `chan struct{}` capacity 1; acquire with `select { case g.slot <- struct{}{}: case <-ctx.Done(): }`; release `<-g.slot` in `defer`. Unlike `sync.Mutex`, waiting can be canceled.
- **Gap:** while holding the slot, `wait := MinInterval - time.Since(g.last)`; if > 0, `select` on `time.After(wait)` / `ctx.Done()`; set `g.last` after the call. Retries go through the same slot, so they count against the limit.
- **Priority:** visitor path does `visitors.Add(1)` / `defer visitors.Add(-1)`; warm-up, before each key, waits (`time.After(100ms)` / `ctx.Done()`) while `visitors.Load() > 0`. A warm-up call already in flight finishes first, so a visitor waits at most one call extra.
- **Warm-up goroutine:** started by `main.go` with the signal context; on Ctrl-C the context ends, `WarmUp` returns, `main` waits for it (a `done` channel) before exiting. That's the "no leak" answer for the audit.
- **File:** write to a temp file in the same directory (`os.CreateTemp`), close it, then `os.Rename` over `geocache.json`. Rename replaces in one step, so a crash never leaves half a file. Copy `found` with `maps.Clone` under `mu`, unlock, then save the copy (the file write never holds `mu`). No `saveMu` (decided 2026-11-30): `Locate` holds the slot until it returns and saves inside it, so two saves never overlap and an older copy can never overwrite a newer one.
- Timing: first start ever ≈ 193 calls + retries ≈ 3–4 min in the background. Visitors before that wait ≈ 1 s per uncached location, watching pins appear.

## Parsing and exact output rules
- Request: `GET {BaseURL}/search?q=<query>&format=jsonv2&limit=1`; build with `url.Values`, never string concatenation.
- Response: JSON array; `[]` → `ErrLocationNotFound`; non-`200` → error; use element 0.
- Queries: `place, country` with underscores → spaces (`los angeles, usa`), then `place` alone. A key without `-` → one query only.
- File `geocache.json` (repo root, Policy): `{"nagoya-japan":{"lat":35.18,"lon":136.9},…}` (`json.Marshal` of `map[string]Coordinates`; keys sorted by `encoding/json`). Not-found keys are not saved.
- Endpoint JSON: exactly `{"location":"<key>","label":"<label>","lat":<number>,"lon":<number>}`, `Content-Type: application/json; charset=utf-8`, no `Cache-Control` header. Encode to memory first (`json.Marshal`), like `suggestions.go`.
- Warm-up log lines (Policy, exact): `geocoding warm-up: <c> of <n> locations already cached`, then `geocoding warm-up done: <found> found, <notfound> not found, <failed> failed` or `geocoding warm-up stopped`. Cache file problem: `ignoring geocache.json: <error>`.
- Existing cards: visible text unchanged; each date becomes `<time datetime="2006-01-02" data-stop="n">Jan 2, 2006</time>`; each card `data-location="<key>"`. With JS, `map.js` makes each card clickable (`tabindex="0"`, `role="button"`, Enter/Space) to scroll to the map (`scrollIntoView({block: "center"})`; the site already sets smooth scrolling) and fly to its pin.
- `tourOrder`: collect (date, key, group index, date index), sort by date then key, number 1…N. Same rule as the existing `buildConcerts` tie-break, so card order and stop order never disagree.
- Legend row text: `<n>. <Place> → <Place>` (place part of the label), with a colour chip.
- Status line (Policy, exact):
  - loading: `Placing concerts on the map… X of N`
  - all ok: `All N locations placed.`
  - partial: `Placed X of N locations. Not found: A, B.` (labels in stop order)
  - library missing: `The map could not be loaded.`
  - `<noscript>`: `Turn on JavaScript to see the map.`
- Intro sentence (Policy, F6): `Each pin is a concert location. Each coloured arrow is one move between concerts; the numbered legend shows the order. Click the map to zoom with the scroll wheel, or click a stop above to jump there.`
- Pin and other styling: see §Visual design. Zoom on stop-row click: level 8 (Policy).

## Visual design (match the site)
Your request (D7): the map must look like the rest of the artist page. Reuse the tokens in `web/static/css/common.css`; add no new fonts or colour schemes.
| Element | Style (from existing CSS) |
|---|---|
| Section | New `<section class="map-section">` in `.artist-content`, after "Every stop" (your choice, D9: hero → members → Every stop → **Tour map** → footer); heading `<h2>Tour map</h2>` like the other `h2` |
| Map box | `background: var(--surface)`, `border: 1px solid var(--line)`, `border-radius: 0.85rem` (like `.concert-card`), `overflow: hidden`; height ≈ 420px desktop, 320px ≤ 680px |
| Tiles | OSM tiles darkened to fit the dark site: on `.leaflet-tile-pane`, `filter: invert(1) hue-rotate(180deg) brightness(.85) contrast(.9) saturate(.5)` (Policy) |
| Pin | The logo pin from `base.html` (same SVG path) in an `L.divIcon`: fill `var(--accent)` `#e07bff`, dark outline, soft shadow, tip on the coordinates |
| Legs / arrows | Colours from the formula above; arrow = small triangle, same colour, dark outline |
| Popup (click) | `marker.bindPopup`. Content, top to bottom: `Stop <n>` (n = card/pin number; `0.75rem`, uppercase, `var(--accent)`), location label (bold, `var(--text)`), one line per date (`var(--muted)`, `0.85rem`). Restyle Leaflet's white box: `var(--surface-raised)` background, `1px solid var(--line)`, radius `0.85rem`, tip and close ✕ in the same colours. One popup open at a time (Leaflet default) |
| Label (hover) | `marker.bindTooltip(label, {direction: "top"})`: location label only, on mouse hover/keyboard focus; `var(--surface-raised)`, `var(--text)`, `1px solid var(--line)`, radius `0.5rem`, `0.8rem`. Touch screens have no hover: a tap opens the popup instead |
| Zoom buttons, attribution | `var(--surface)` background, `var(--text)` icons, `var(--line)` borders; attribution text `var(--muted)` |
| Legend | Pills like `.member-list li` (`var(--surface)`, `1px solid var(--line)`, radius `999px`, `0.85rem`), each with a short colour bar |
| Every stop cards | Unchanged look. With JS only: `cursor: pointer`, hover/focus border `var(--accent)` |
| Pin number | Pin shows its card's number (the `.concert-card::before` counter) in `#1f2329` bold on the accent pin, instead of the logo's dot |
| Status line | `var(--muted)`, `0.85rem`; spinner in `var(--accent)` |
| Focus | Existing `:focus-visible` (3px accent outline) on map, rows and legend |
All new rules go in `web/static/css/artist.css` (yours); `common.css` and `base.html` stay unchanged.

## Common mistakes
- A hardcoded city → coordinates table: not geocoding (Audit Q2 fails). `geocache.json` is fine only because the program writes it from real geocoding.
- Calling Nominatim from `map.js`: breaks the rate limit and hides the Go side.
- All geocode requests at once from the browser → long queue, timeouts.
- Holding the cache lock during HTTP → cache hits wait behind a slow call.
- Retry outside the slot → two calls within 1 s.
- Forgetting to wait for the warm-up goroutine on shutdown, or not passing it a context.
- Writing `geocache.json` directly (crash → corrupt file) or committing it.
- Using group order for the path → revisits disappear. Not unwrapping longitudes → lines across the world.
- Arrow angle from lat/lon instead of projected points → arrows point slightly off.
- Accepting any `location` text on `/api/geocode` → open proxy to Nominatim. Only catalogue keys.
- Swapping lat/lon (Leaflet takes `[lat, lon]`). Forgetting OSM attribution. Unit tests hitting live services.

## External rules (checked 2026-11-18)
- **Nominatim policy:** "an absolute maximum of 1 request per second" for the whole app; identifying `User-Agent` ("stock User-Agents as set by http libraries will not do"); "Results must be cached on your side"; repeating the same query can get a client blocked; smaller one-time bulk tasks "may be permissible" single-threaded from one machine; no autocomplete; no grid/town-list crawling. Our warm-up (≈190 names once, serial, cached in `geocache.json`) fits; never add search-as-you-type over it.
- **OSM tile policy:** URL exactly `https://tile.openstreetmap.org/{z}/{x}/{y}.png`; "Do not set a restrictive Referrer-Policy that prevents the Referer header being sent" (violators "may be blocked without notice"); attribution clearly on the map, not hidden; no prefetching beyond the viewport. Sources: operations.osmfoundation.org/policies/nominatim and /policies/tiles.
- **Referrer change (D11):** `strict-origin-when-cross-origin` = the browser default. Other sites get only `http://localhost:8080`. No effect on the Groupie API or Nominatim (called from Go, which ignores this header) or on our own routes.
- **Leaflet:** current release on cdnjs is 1.9.4. Integrity hashes (cdnjs API, 2026-11-18), used with `crossorigin="anonymous"` in `artist.html`:
  - `https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.css` → `sha512-Zcn6bjR/8RZbLEpLIeOwNtzREBAJnUKESxces60Mpoj+2okopSAcSUIUOseddDm0cxnGQzxIR7vJgsLZbdLE3w==`
  - `https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.js` → `sha512-BwHfrr4c9kmRkLw6iXFdzcdWV/PGkVgiIyIWLLlTSXzWQzxuSg4DiQUCpauz/EWjgk5TYQqX/kvn9pG1NpYfqg==`
  - A hash belongs to one exact file: changing the version means fetching new hashes, or the browser blocks Leaflet (status `The map could not be loaded.`).
  - **`crossorigin="anonymous"` is required on every tag that has `integrity`.** The files come from another site (cdnjs), and the browser checks a cross-site file's hash only when it is fetched in CORS mode; without `crossorigin`, it blocks the file and Leaflet never loads. `anonymous` = no cookies sent to cdnjs.
    ```html
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.css" integrity="sha512-Zcn6…3w==" crossorigin="anonymous">
    <script src="https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/leaflet.js" integrity="sha512-BwHf…qg==" crossorigin="anonymous" defer></script>
    ```
    (`…` = the full hashes above.)
- **Nominatim response (live, 2026-11-18):** array of objects; `lat`/`lon` are strings (`"49.9995205"`); many other fields (ignored); no match → `[]`. Mainz is at 49.9995, 8.2736 (the subject's `49,59380 8,15052` is only a format example).

## Open Questions
Decided by you (2026-11-18): **D1** Nominatim + Leaflet, no API key. **D2** background warm-up + `geocache.json` + visitor priority. **D3** retry with the place alone. **D4** Toronto/Montreal: use the geocoder's result. **D5** styled pins, one colour per leg, midpoint arrows, legend. **D6** zoom: auto-fit, wheel after click, click a card to fly there. **D7** the map matches the existing site design. **D8** the existing "Every stop" cards are the list; pins use their numbers. **D9** Tour map after Every stop. **D10** leg colours from a fixed palette, never the same twice in a row. **D11** `Referrer-Policy: strict-origin-when-cross-origin`. **D12** Leaflet 1.9.4 from cdnjs with integrity. **D13** team docs (`PRD.md`, `template-contract.md`) left untouched; conflicts recorded here. **D14** `.gitignore` gets `geocache.json`; `CLAUDE.md` stays tracked. **D15** hover label with the location name; popup starts with `Stop <n>`.

Recorded conflicts (D13, no action): existing PRD §6.2/§7 say no request-time API calls, cache writes or app goroutines (geocoding is the one exception, isolated in `Geocoder`); PRD §4.2 lists geolocalization as future; `template-contract.md` lists card `Dates` as strings (now `{Text, DateTime, Stop}` + `LocationKey`).

Policy defaults (keep unless you change them):
1. Error codes: upstream failure `502`; no match / unknown key `404`; bad parameter `400`; bodies plain text from `http.Error`.
2. Audit `florence italia` = API `florence-italy` → `Florence, Italy`.
3. Leaflet is browser JS, so "only standard Go packages" is respected; confirm with your campus if unsure.
4. Toronto/Montreal (D4): Nominatim gives towns in Iowa and Missouri for `toronto, usa` / `montreal, usa`; explain to the auditor that the API data says USA.
5. Same-date stops ordered by relation key.
6. Not-found keys remembered until restart, not saved; errors never cached.
7. Timeout 5 s; interval 1 s; priority poll 100 ms; zoom 8 on card click.
8. `geocache.json` in the repo root; invalid file → ignored with a log line.
9. Darkened OSM tiles via CSS filter. Not CARTO's dark tiles: checked 2026-12-09, `basemaps.cartocdn.com/dark_all` now answers every tile with an "API KEY REQUIRED" image, and an API key breaks D1.
10. `User-Agent`: `groupie-tracker-geolocalization/1.0 (Zone01 student project)`, no email.
11. Teammates' files changed minimally (`foundation.go`, `main.go`, two router tests).
