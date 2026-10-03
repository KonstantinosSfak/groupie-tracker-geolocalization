# Kostis → Spiros: Task 02 integration handoff

> **Status (2026-10-03): integrated.** `web.NewHandler` registers the artist
> handler (both `/artists` and `/artists/` so the mux never redirects), renders
> HTML 404/405 through `renderClientError`, and applies logging → security →
> recovery → router. `groupie.LoadCatalogue` uses `fetchRelations` with the
> shared startup context, and `main.go` no longer uses a fixture. The text below
> is the original handoff, kept for reference.

Reviewed checkpoint: `4a43efe` on `kostis`, 2026-09-28.

The relation operation, artist handler, error rendering, and three middleware components are implemented and tested directly. Production startup and central route registration are still pending. This note describes the existing code; it does not change the frozen [API](api-contract.md) or [template](template-contract.md) contracts.

## Entry points and dependencies

| Component | Existing entry point | Dependencies |
|---|---|---|
| Relation fetch | [`fetchRelations(ctx, client, baseURL)`](../internal/groupie/relation.go) → `(relationCollectionJSON, error)` | Startup context, injected `*http.Client`, API base URL |
| Artist detail | [`artistHandler.ServeHTTP`](../internal/web/artist.go) | `finder` implementing `ArtistFinder`; loaded `*Templates` |
| Client errors | [`renderClientError(w, templates, data)`](../internal/web/errors.go) | `clientErrorPageData`: `Title`, `Status`, `Heading`, `Message` |
| Internal errors | [`renderInternalError(w, page)`](../internal/web/foundation.go) | Standalone internal-error template; missing/failing template uses plain text |
| Recovery | [`recoverPanics(next, templates, logger)`](../internal/web/middleware_recovery.go) | Next `http.Handler`, loaded templates, non-nil `*log.Logger` |
| Security headers | [`securityHeaders(next)`](../internal/web/middleware_security.go) | Next `http.Handler` |
| Request logging | [`requestLogging(next, logger)`](../internal/web/middleware_logging.go) | Next `http.Handler`, non-nil `*log.Logger` |

Lowercase symbols are accessible from other files in the same Go package. Assemble the relation loader inside `internal/groupie` and the web handlers/middleware inside `internal/web`. JSON transport types remain internal to `groupie`; `cmd/groupie-tracker` cannot call these lowercase symbols directly. No exported constructors or shared-contract changes are introduced by this handoff.

## Relation startup integration

- Call `fetchRelations` with the shared startup context and configurable client/base URL. The contract specifies a 10-second client timeout and a 15-second overall startup deadline.
- It requires a non-null `index` array; validates positive, unique IDs, nonblank location keys, nonempty date lists, and canonical valid `DD-MM-YYYY` dates; and handles transport, status, body-read, and JSON failures.
- Empty, null, and absent concert maps are valid. An entirely missing relation record is a different case.
- Spiros's coordinator joins artists and relations by ID, rejects missing/orphaned relationships or any failed operation, prepares parsed application data and deterministic ordering, and publishes only a complete snapshot. Request handlers perform no API calls.

## Artist and client-error wiring

Load templates through [`LoadTemplates`](../internal/web/templates.go). Supply a catalogue implementing [`ArtistFinder.FindArtist(id int) (groupie.Artist, bool)`](../internal/web/catalogue.go). The current fixture catalogue in `cmd/groupie-tracker` only supports listing/filter options and cannot supply artist detail.

Register the artist handler while preserving its existing precedence:

1. Unknown route shape, missing ID segment, or extra segments → HTML `404`.
2. Unsupported method on a known artist route → HTML `405` with `Allow: GET`.
3. Malformed or non-positive ID → HTML `400`.
4. Absent positive ID → HTML `404`; an existing artist → buffered HTML `200`.

The handler prepares readable dates/location labels, preserves catalogue ordering, counts concert dates, and renders the controlled no-concert state.

The [foundation router](../internal/web/foundation.go) still uses plain-text unknown-route and method errors. Connect those paths to `renderClientError` with safe messages, retaining `Allow: GET` on `405`. Verify mux matching does not replace the intended responses with automatic redirects or plain-text method errors. Central registration belongs to Spiros; Kostis provides the error rendering behavior and tests.

## Middleware order

Request execution order: **request logging → security headers → panic recovery → router**.

Logging surrounds recovery so a recovered panic produces the final `500` status and byte count in the request log. Set security headers before any handler or recovery response can commit. Apply the chain to the application router, including error and static-asset paths.

- Security policy: `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`.
- Request-log fields: `method`, `path`, `status`, `bytesWritten`, `elapsedTime`. Method/path are quoted; the path excludes query strings. Empty responses log `200`, and byte totals use actual write results.
- Configure the injected logger to write to stderr during application setup.
- A panic before commitment logs its diagnostic and renders standalone HTML `500`, with a minimal plain-text fallback. After commitment, recovery logs the panic and leaves the existing response intact.

## Verification and remaining work

Existing coverage is in the relation tests and [`artist_test.go`](../internal/web/artist_test.go), [`artist_page_test.go`](../internal/web/artist_page_test.go), [`errors_test.go`](../internal/web/errors_test.go), and the [recovery](../internal/web/middleware_recovery_test.go), [security](../internal/web/middleware_security_test.go), and [logging](../internal/web/middleware_logging_test.go) tests. Tests use local fixtures, fake handlers/catalogues/transports, and local test servers; they do not call the live API.

At the reviewed checkpoint, `go test ./...`, `go test -race ./...`, and `go vet ./...` passed, and `gofmt -l .` was clean. These results verify the implemented components and tested middleware composition, not completed startup/router integration.

After wiring, verify through the assembled router:

- Existing and absent artists, invalid IDs, unknown paths, and unsupported methods produce the required HTML/status/`Allow` behavior.
- Security headers reach normal pages, client errors, static assets, and recoverable `500` responses.
- Logs capture final status/size and elapsed time, omit query values, and reach stderr.
- Startup uses the validated production snapshot; fixture-only startup is replaced within Spiros's scope.

Then rerun the project tests, race checks, vet, and formatting checks. Task 02 integration remains open until this handoff is reviewed and the required connections are verified.

