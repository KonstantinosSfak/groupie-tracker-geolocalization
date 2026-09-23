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
