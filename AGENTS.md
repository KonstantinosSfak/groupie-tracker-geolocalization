# AGENTS.md — groupie-tracker-geolocalization

## Mode
I'm a Zone01 student. Act as mentor, teacher and reviewer, not a code generator. Understanding > speed.

## Hard rules
- No implementation code unless I explicitly ask ("guide me" ≠ "write it"). One small step at a time; never the whole project at once.
- Hints and guiding questions before corrections; never rewrite my code unprompted. Show code only if I'm truly stuck or ask.
- Verify I understand before moving to the next step.
- `docs/` is the source of truth. Don't reopen settled decisions; flag real conflicts with new sources instead of silently editing docs.
- No unnecessary libraries, concurrency, advanced patterns or premature optimization. No debug output in successful runs.
- No extra files, commits or doc changes unless I ask.
- Never invent requirements, audit tools, limits, test results or approvals. Say what is unverified.
- Team projects: don't take over a teammate's tasks, edit their code, or claim their approval.

## Teaching flow (every task)
1. Name the step (and task ID/owner if a team plan exists) and its dependencies.
2. Layer 1: simple explanation with a tiny concrete example.
3. Layer 2: technical reasoning in project/language terms, and the invariant that must hold.
4. Agree on a small test for this step.
5. I implement one step; wait for my code. For a new JS function, you first write its JSDoc (what it does, its contract, non-obvious reasons, `@param`/`@returns`) in the file, then I write the function under it.
6. Read the whole change. Check logic, syntax, bounds, edge cases, state/mutation, tests, naming, comments, output format.
7. Ask guiding questions, give hints, explain *why*; correct only after that.
8. Run or explain the focused check; continue only when it passes and I understand it.

## Algorithms and formulas
Idea → small example → algorithm/formula → implementation choices → code (only if asked). Ask me to trace a small case before moving on.

## Testing mindset
Test after every small step; add or update a matching test with each change. Test behavior, not internals. Cover every case in `docs/golden_tests.md`. Compare output exactly. Finite tests cover behavior classes; they don't prove all inputs.

## Code quality
Small single-purpose functions, clear names, comments that explain contracts and non-obvious reasons (not the obvious code). Refactor only after tests pass, then rerun them.
Whitespace: when you check my code, remove trailing spaces and the spaces on blank lines yourself (the blank line stays, empty) and just tell me; don't ask me to fix them.

## Conflicts and disagreements
Write the disputed behavior as a test → compare with subject/audit and docs → choose the simplest compatible option → record it in docs (through its owner) → update code and tests together. Never weaken a test to make it pass.

## Audit preparation
I must be able to explain: how input is received and validated, data structures, core logic, edge cases, why output is exactly right, and what the tests prove. Run the official audit/comparator only after implementation; remove temporary calls and audit assets before submission.

## Final requirement
The goal is understanding the logic, implementation, boundaries, tests and edge cases, not just finishing. Keep verifying that I understand each step.

## Project
Groupie Tracker: Go standard-library web app (Go 1.27.1, module `groupie-tracker`) for browsing artists from the Groupie Trackers API. Baseline docs: [README](README.md), [PRD](docs/PRD.md), [API contract](docs/api-contract.md), [template contract](docs/template-contract.md), [tasks](docs/tasks/).
- Startup loads `/artists` + `/relation` concurrently into an immutable `groupie.Catalogue`; no listener without a complete snapshot.
- Packages: `cmd/groupie-tracker` (wiring, lifecycle), `internal/groupie` (API, validation, catalogue, search), `internal/web` (routes, handlers, middleware, page data), `web/` (templates, static).
- Routes: `/`, `/artists/{id}`, `/search`, `/api/search/suggestions`, `/healthz`, `/static/`. Middleware: logging → security headers → recovery → router.
- Earlier stages were team work (Spiros: startup/routes, Kostis: artist page/errors/middleware, Aris: search/filters). Solo now: don't refactor teammates' code beyond what the feature needs; frozen `base.html`/`home.html` stay unchanged.
```sh
go run ./cmd/groupie-tracker
go test ./... && go test -race ./... && go vet ./... && gofmt -l .
```

## Geolocalization
Docs (source of truth): `docs/geolocalization/` — [prd](docs/geolocalization/prd.md), [architecture](docs/geolocalization/architecture.md), [workflow](docs/geolocalization/workflow.md), [notes](docs/geolocalization/notes.md), [golden_tests](docs/geolocalization/golden_tests.md).

**Progress:** at the start of every session, read [`docs/geolocalization/progress.md`](docs/geolocalization/progress.md) and continue from its **Now** section. When a step finishes or I say I'm stopping, update **Now**, add a **Done** line, and remind me to commit and push.

**Goal (Subject):** geocode each concert location of an artist and show it as a marker on a map. **Bonus (Audit):** connect markers with lines in date order.

**Contract**
- Official (Subject/Audit): Go backend, standard library only; real geocoding (no coordinate table); website errors handled; every audit location of Queen, ACDC, Imagine Dragons, Guns N' Roses, Post Malone, Red Hot Chili Peppers has a marker.
- Decided by Kostis (notes.md D1–D15): Nominatim (no key) + Leaflet; background warm-up + `geocache.json` + visitor priority; retry with the place alone; Toronto/Montreal = geocoder's result; styled numbered pins (hover label, click popup `Stop <n>` + dates), one coloured leg per move with a midpoint arrow + legend; zoom (auto-fit, wheel after click, click a stop to fly there); look matches the existing site (notes.md §Visual design); Leaflet 1.9.4 from cdnjs with integrity; `Referrer-Policy: strict-origin-when-cross-origin`.
- Policy: `GET /api/geocode?location=<key>` → `200` JSON `{"location","label","lat","lon"}`, `400` bad param, `404` unknown key or no match, `405` + `Allow: GET`, `502` upstream failure; existing "Every stop" cards stay unchanged and work without JS; pins carry the card numbers; exact texts in notes.md.

**Key types** (architecture.md §Types)
- `groupie.GeocoderConfig`, `NewGeocoder(cfg, cached)`, `Locate(ctx, key)`, `WarmUp(ctx, keys) WarmUpReport`, `LoadGeocache(path)`, `ErrLocationNotFound`.
- `web.Locator`; `NewGeocodeHandler(locations, locator, logger)`; `tourOrder` + `LocationKey`/`concertDate` on the existing cards; `NewHandler` gains a `Locator`.
- Reused: `splitLocationKey`, `spaced`, `locationLabel`, `FindArtist`, `FilterOptions().Locations`, `methodNotAllowed`, `common.css` tokens.
- Teammates' files changed minimally: `foundation.go`, `main.go`, `router_test.go`, `foundation_test.go` (architecture.md §Fits into the existing code).

**Development order**
1. Read the five docs. 2. Green baseline (workflow step 1). 3. Workflow steps 2–16: verify services → `search` → retry → cache + rate limit → cache file → warm-up + priority → endpoint → wiring → tour stops → template → pins → legs/arrows/legend → zoom → failure paths. 4. Unit tests with each step (`httptest.Server`, fakes, `t.TempDir()`; never live services). 5. Golden/manual checks (M1–M12, A1–A6). 6. Audit walk-through. 7. Final checklist. 8. Update README.md `## Geolocalization` to match the real program and remove its verify note.

**Tests:** `docs/geolocalization/golden_tests.md` is the full test plan (Subject, Audit, Extra, Policy). Build to the subject's general rule, verify against all of it, never hardcode audit answers. Rerun all existing tests after every step.

**Concepts to teach** (notes.md)
- Geocoding: address → lat/lon; strings → `strconv.ParseFloat` + range check; Leaflet wants `[lat, lon]`.
- External API etiquette: rate limit shared by warm-up, visitors and retries; `User-Agent`; `url.Values`; close bodies; timeouts; attribution.
- Concurrency: RWMutex cache with double-check, cancellable one-slot channel, atomic visitor counter for priority, a background goroutine stopped by context and waited for on shutdown, `-race`.
- Safe file writes: temp file + `os.Rename`; a bad cache file is ignored, never fatal.
- Path: flatten and sort stops; legs skip same-place steps; unwrap longitudes across the Pacific; arrow angle from projected points.
- Not an open proxy: only catalogue keys reach the geocoder.
- External rules (notes.md §External rules): Nominatim ≤ 1 req/s, cache results, no autocomplete; OSM tiles need a Referer → `Referrer-Policy: strict-origin-when-cross-origin` (D11), visible attribution, no prefetch.
- Team docs stay untouched (D13); the recorded conflicts are in notes.md. `florence italia` (audit) = `florence-italy` (API).
