# Kostis — Progress Log

## 2026-09-23 — Implementation review

Scope: [Task 02 — Artist Detail and HTTP Reliability](docs/tasks/02-kostis-artist-reliability.md), following [AGENTS-kostis.md](AGENTS-kostis.md).

Status: **in progress**. Relation fetching and its tests are implemented; relation-content validation is the next unfinished step. Artist-detail HTTP handling and reliability middleware remain pending.

### Implemented so far

- Added `fetchRelations(ctx, client, baseURL)` in `internal/groupie/relation.go`.
  - Builds a context-aware `GET` request to `/relation` using an injected HTTP client and configurable base URL.
  - Returns request-construction and transport errors.
  - Rejects non-2xx responses with a status error that does not include the upstream body.
  - Closes the response body, reads it, and wraps body-read errors.
  - Decodes JSON into `relationCollectionJSON` and wraps JSON errors.
- Added fixture decoding and endpoint tests in `internal/groupie/relation_test.go`, covering successful requests, HTTP failures, empty/malformed/truncated JSON, trailing data, and incompatible JSON field types.
- Added transport tests in `internal/groupie/relation_transport_test.go`, covering malformed URLs, transport failure, context cancellation/deadlines, client timeout, body-read failure, and response-body closure.
- Added content-validation tests in `internal/groupie/relation_validation_test.go` for missing/duplicate IDs, invalid locations, empty date lists, invalid calendar dates, and incorrect date formatting. **These rejection tests are written but currently fail because validation is not implemented.**
- Added valid-content cases covering an ID unrelated to collection position, leap-day dates, and empty/null/absent concert mappings. These cases pass.
- Relation tests use local `httptest.Server` instances, fixtures, and fake transports; they do not depend on the live API.

### Existing Phase 0 foundation available for Task 02

These pieces already exist in the shared foundation; their presence does not mean the complete Task 02 visitor flow is implemented.

- API transport/application types and the `ArtistFinder` lookup interface are defined.
- `artist.html` and `artist.css` provide the artist layout, facts, members, concert groups, show-count placeholder, back navigation, and empty-concert presentation.
- `client-error.html`, standalone `internal-error.html`, and `error.css` exist.
- Template loading uses separate base/page sets for normal pages and independently parses the internal-error template.
- `renderPage` buffers HTML before writing; `renderInternalError` provides a standalone HTML response and a plain-text fallback.
- Foundation routes provide unknown-route `404` and known-route `405` with `Allow: GET`, currently using plain-text errors rather than the required client-error page.
- Existing web tests cover page-template sets, standalone internal-error template rendering, and basic foundation routes. They do not yet verify the full Task 02 error/recovery flow.

### Verification

Ran the existing focused package tests:

```sh
GOCACHE=/tmp/groupie-kostis-go-cache go test ./internal/groupie ./internal/web
```

- `internal/web`: **PASS**.
- `internal/groupie`: **FAIL** — all 17 cases in `TestFetchRelationsInvalidContent` accept invalid content instead of returning an error. No other failures were reported.
- The first sandbox attempt could not write the default Go cache; using a temporary cache resolved that. Local test-server sockets required running the same tests outside the sandbox.
- Full-project tests, race checks, vet, and formatting checks were not run during this documentation update.

### Remaining work

1. Implement relation-content validation according to PRD section 5.2: usable IDs, duplicate detection, nonblank location keys, nonempty date lists, and strict valid `DD-MM-YYYY` dates. Preserve the permitted no-concert representations.
2. Review endpoint shape validation beyond JSON type errors and finish the relation operation for integration. Coordinate missing/orphaned relation checks with Spiros's ID-based snapshot join; startup coordination remains his ownership.
3. Implement `GET /artists/{id}` using `ArtistFinder` and fakes: validate IDs, return `400` for malformed/non-positive IDs, `404` for absent positive IDs, and `200` with prepared artist data.
4. Prepare display dates/location labels and total concert-date show counts, consuming the agreed deterministic concert ordering.
5. Connect `400`, `404`, and `405` responses to base + `client-error.html`, preserving `Allow: GET` for unsupported methods on known routes.
6. Add panic recovery, security headers, and agreed request logging in separately owned middleware files.
7. Add handler/error/middleware tests for expected artist data, empty concerts, safe visitor errors, buffered-render failures, standalone `500` behavior, plain-text fallback, and recoverable panics.
8. Provide reviewed relation and handler entry points for Spiros to integrate, then complete the applicable project quality checks.

### Next checkpoint

Implement the smallest relation-validation step and rerun the corresponding cases in `TestFetchRelationsInvalidContent`. The HTTP/JSON fetching foundation is already in place; the current failing tests identify the missing validation behavior.

## 2026-09-24 — Resume review

Status: **in progress**. The implementation has advanced beyond the previous entry: relation-content and response-shape validation are implemented, and both focused packages pass. The next checkpoint is artist-detail path/ID validation.

### Progress verified

- `fetchRelations` rejects non-positive and duplicate IDs, blank location keys, empty date lists, invalid calendar dates, and noncanonical `DD-MM-YYYY` strings. Parsing and formatting the date back to the required layout enforces exact formatting.
- The response must contain a non-null `index` array. `TestFetchRelationsInvalidShape` covers null/missing index and incompatible envelope/field types.
- Empty, null, and absent concert mappings remain accepted. Missing/orphaned relation checks still belong to Spiros's ID-based snapshot join.
- `internal/web/errors.go` now buffers base + client-error rendering, commits the requested status only after successful rendering, and falls back to the standalone internal-error renderer on template failure.
- `internal/web/artist.go` now defines a handler using `ArtistFinder` and templates. Its method guard renders a safe `405` page with `Allow: GET`; its `GET` branch is still empty.
- The artist handler is not yet registered in the foundation router. Dedicated artist-handler and client-error-renderer behavior tests are still pending; passing foundation tests do not establish this coverage.

### Verification

```sh
GOCACHE=/tmp/groupie-kostis-go-cache go test ./internal/groupie ./internal/web
```

- `internal/groupie`: **PASS**, including the previously failing content-validation cases and response-shape cases.
- `internal/web`: **PASS**.
- The sandbox blocked local test-server sockets; rerunning the same focused command outside the sandbox passed.
- No production code was changed during this review. Full-project tests, race checks, vet, and formatting checks were not run at this checkpoint.

### Next checkpoint and remaining work

Continue in `artistHandler.ServeHTTP` with route/ID validation: requests matching `/artists/{id}` need an integer ID greater than zero; malformed or non-positive IDs render a safe `400` through `renderClientError`. Unknown routes and extra path segments remain `404`, distinct from malformed IDs. Keep method enforcement limited to known routes.

After reviewing that small step, add fake-based handler tests and artist lookup (`404` for an absent positive ID), then prepare and render the successful detail page. Concert display/show counts, remaining client-error wiring, middleware, failure-path tests, and integration handoff remain unfinished. Central route registration and startup coordination remain Spiros's ownership.


### Artist-handler mentoring checkpoint

- Added route-shape checks (`404`), method enforcement (`405` with `Allow: GET`), and integer/positive-ID validation (`400`) in that order.
- Added the `ArtistFinder` lookup and missing-artist `404` response.
- Added `concertPageData`, `artistDetailCard`, and `artistPageData`, plus `prepareArtistPage` to format dates and location labels, preserve catalogue ordering, and count every concert date.
- **Placement issue corrected:** the missing-artist branch renders its `404` and returns; successful page preparation/rendering now follows that branch. Source review confirms the intended control flow.
- Re-ran `go test ./internal/web` with the temporary Go cache: **PASS**. Existing tests do not exercise the new artist handler or preparation helper, so this does not verify their behavior.
- Next: add fake-based artist-handler tests, starting with an existing artist returning `200` and expected HTML, then missing-artist `404`, input/method cases, and page-preparation coverage. Central route integration and the remaining reliability work are still pending.


### Artist and error tests added

Added tests at Kostis's request; production implementation files were not changed during this testing step.

- `internal/web/artist_test.go`: a fake `ArtistFinder` records requested IDs. Tests exercise the actual artist handler with real templates and `httptest.ResponseRecorder`: existing artist details and escaped HTML, nil/empty concerts, malformed/non-positive/overflowing IDs, missing artists, unknown paths/extra segments, method enforcement and `Allow: GET`, and route/method/ID precedence. Invalid requests must not query the catalogue. Tests also catch a missing artist accidentally continuing into detail rendering and verify that an artist-template failure produces a safe buffered `500`.
- `internal/web/artist_page_test.go`: checks prepared artist fields, readable location labels, formatted dates, preservation of catalogue order and source data, total concert-date counts, and nil/empty concert mappings.
- `internal/web/errors_test.go`: checks base + client-error `400`/`404`/`405` pages, HTML escaping, buffered client-error failure, standalone internal-error rendering, and safe plain-text fallback when the internal-error template is missing or fails during execution.
- All new tests use fixed local data, fake catalogue lookups, real local templates, or deliberately failing in-memory templates. They do not call the live API or wait for startup integration.

Verification completed with `GOCACHE=/tmp/groupie-kostis-go-cache` for Go commands:

- `go test ./internal/web`: **PASS**.
- `go test ./...`: **PASS**.
- `go test -race ./...`: **PASS**.
- `go vet ./...`: **PASS**.
- `gofmt -l .`: **clean** (no files listed).

The new artist and error behavior is now covered at handler/helper level. These tests instantiate `artistHandler` directly; they do not establish central router registration or startup integration. Remaining Task 02 work includes the integration handoff, shared route client-error wiring, panic recovery, security headers, request logging, and tests for those middleware paths.

## 2026-09-28 — Panic recovery and middleware tests

Status: **in progress**. Kostis implemented response-commitment tracking and connected it to panic recovery during the mentoring checkpoint:

- `recoveryResponseWriter.WriteHeader` forwards informational statuses without committing, tracks the first final status, and ignores later status writes.
- `Write` tracks the implicit `200` before forwarding the body and preserves the underlying byte count and error.
- `recoverPanics` creates a wrapper per request, passes it to the next handler, logs recovered panics, and renders the standalone `500` only when a panic occurs before commitment.
- The commitment check was moved inside the panic branch so normal handlers that write nothing do not incorrectly receive `500`.

Added `internal/web/middleware_recovery_test.go` at Kostis's request. Production implementation files were not changed during this testing step.

- Tests cover safe standalone HTML and private panic logging, including a panic after setting headers but before writing a status or body.
- Missing/failing internal-error templates produce the exact plain-text fallback without partial HTML or diagnostics.
- Normal empty, header-only, explicit-status, and body responses remain unchanged and produce no panic log.
- Panics after explicit or implicit commitment preserve the original status/body without appending an error page.
- Reusing the middleware across requests verifies independent commitment state.
- A recording writer verifies informational statuses followed by explicit/implicit final statuses, recovery after early hints, suppression of later status writes, and propagation of partial-write counts/errors.
- Tests use local templates, fake handlers, response recorders, and a recording writer; no live API is involved.

Verification completed with `GOCACHE=/tmp/groupie-kostis-go-cache` for Go commands:

- Focused recovery/writer tests with `-count=1`: **PASS**.
- `go test ./...`: **PASS**.
- `go test -race ./...`: **PASS**.
- `go vet ./...`: **PASS**.
- `gofmt -l .`: **clean**.

These tests exercise the middleware directly; central router registration remains pending. Next: continue with the agreed security headers and request logging in separately owned middleware files, then complete the shared client-error wiring and integration handoff with Spiros.

## 2026-09-28 — Security headers and middleware tests

Status: **in progress**. Kostis added `internal/web/middleware_security.go`. It sets `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, and `X-Frame-Options: DENY` before calling the next handler. These values were selected during the mentoring checkpoint; the PRD requires basic security headers without prescribing exact values.

Added `internal/web/middleware_security_test.go` at Kostis's request. Production implementation files were not changed during this testing step.

- Success cases cover empty responses, implicit `200`, explicit status/body, and `204`. They preserve the request, body, status, content type, and unrelated headers, and call the next handler once.
- Header assertions use `recorder.Result().Header` to check the headers present when the response was committed.
- Real artist-handler cases cover `400`, missing-artist/unknown-route `404`, and `405` with `Allow: GET`.
- Composition with `recoverPanics` covers standalone HTML `500` and plain-text fallback when the internal-error template is missing or fails.
- A client-error template failure independently verifies security headers on the controlled `500` response.
- Tests use local templates, fake catalogue lookups/handlers, and response recorders; no live API is involved.

Verification completed with `GOCACHE=/tmp/groupie-kostis-go-cache` for Go commands:

- Focused `TestSecurityHeaders` tests with `-count=1`: **PASS**.
- `go test ./...`: **PASS**.
- `go test -race ./...`: **PASS**.
- `go vet ./...`: **PASS**.
- `gofmt -l .`: **clean**.

Central registration remains pending; tests construct handlers and middleware directly. Next: implement and test request logging, then complete shared client-error wiring and the integration handoff with Spiros.

## 2026-09-28 — Request logging and middleware tests

Status: **in progress**. Kostis implemented `internal/web/middleware_logging.go`: a per-request writer records the first final status and actual bytes written, preserves each write's count/error, and leaves informational statuses open for the final response. The middleware logs method, path, status, total bytes, and elapsed time after the downstream handler returns. Empty responses log `200`; query strings are excluded and method/path values are quoted.

Added `internal/web/middleware_logging_test.go` at Kostis's request. Production implementation files were not changed during this testing step.

- Tests cover empty responses, implicit/explicit statuses, multiple UTF-8 body writes, `204`, and `400`/`404`/`405`, preserving response content, headers, request identity, and one downstream call.
- Each write returns its own count; partial failures contribute only their actual byte count to the log and preserve the underlying error.
- Informational statuses do not replace the final logged status, and later final-status writes are ignored.
- Each request produces one parseable access-log line. Elapsed time is checked against handler/request measurements without sleeps or exact timing expectations.
- Query values are absent from logs, and quotes/newlines in decoded paths remain escaped on one log line.
- Reusing the middleware verifies independent per-request status and byte totals.
- The composed order `requestLogging` -> `securityHeaders` -> `recoverPanics` -> handler logs final HTML/plain-text `500` responses accurately, while preserving responses already committed before a panic.
- Tests use fake handlers/writers, local templates, response recorders, and buffer-backed loggers; no live API is involved.

Verification completed with `GOCACHE=/tmp/groupie-kostis-go-cache` for Go commands:

- Focused `TestRequestLogging` tests with `-count=1`: **PASS**.
- `go test ./...`: **PASS**.
- `go test -race ./...`: **PASS**.
- `go vet ./...`: **PASS**.
- `gofmt -l .`: **clean**.

Central registration and configuring the application logger to write to stderr remain integration work. Next: review the remaining handler/API entry points and shared client-error wiring for the integration handoff with Spiros; direct middleware tests do not establish complete router/startup integration.

## 2026-09-28 — Integration handoff prepared

Prepared [docs/kostis-integration-handoff.md](docs/kostis-integration-handoff.md) against commit `4a43efe`. It records the existing relation, artist, error-rendering, and middleware entry points; their package boundaries and dependencies; the middleware order; and remaining startup/router verification.

The review confirms that the current application still uses the Phase 0 fixture catalogue and foundation router. Artist registration, shared HTML client-error wiring, middleware attachment, stderr logger configuration, and production startup remain integration work with Spiros.

This checkpoint changes documentation only. Local handoff links and whitespace were checked; the previously passing Go checks were not rerun. Task 02 remains in progress pending handoff review and integration verification.
