# API and catalogue contract — Phase 0

Spiros owns this contract. On 2026-09-19, Spiros confirmed that Kostis and Aris
agree with the Phase 0 contracts. Changes to shared Go contracts require team
review.

## Observed collection shapes

Read-only inspection on 2026-09-19 found:

| Resource | Top level | Record fields |
|---|---|---|
| `/artists` | JSON array | `id` number, `image` string, `name` string, `members` string array, `creationDate` number, `firstAlbum` string, and `locations`, `concertDates`, `relations` URL strings |
| `/relation` | Object containing an `index` array | `id` number and `datesLocations` map from location keys to date string arrays |

Both collections contained 52 records. Their ID sets matched, neither
collection had duplicate IDs, and every inspected relation had at least one
location entry. These are observations about this response, not guarantees
about future responses. The application requests these two collection
resources once during production startup. It does not follow per-artist URLs
or request `/locations` and `/dates`.

Records join by `id`, never by collection position. A missing or duplicate
artist/relation ID, an orphaned relation, or invalid required data rejects the
whole startup snapshot. An existing relation with no concerts is valid. See
[PRD §5.2](PRD.md#52-api-investigation-and-remaining-policy) for the detailed
validation decisions.

## Representation boundaries

- Untrusted JSON transport structs stay inside `internal/groupie`. The
  `creationDate` value is a numeric year; `firstAlbum` and relation dates
  arrive as date strings.
- Validated application values are defined in
  `internal/groupie/types.go`. Concert groups retain raw location keys and
  parsed dates; the catalogue orders dates and groups chronologically.
- `internal/web` prepares human-readable labels, dates, page statistics,
  and HTML template data. The location filter displays a readable label but
  submits the raw relation key.
- Snapshot methods must not let callers mutate stored slices or maps. A
  missing positive artist ID is an ordinary lookup absence; the web handler
  maps it to HTTP 404.

The web layer declares small interfaces in `internal/web/catalogue.go` for
listing, detail lookup, search/filtering, and suggestions. Handler tests can
fake only the behavior each handler needs.

## Outbound HTTP ownership for Phase 1

`internal/groupie` owns a configurable base URL and an injected
`*http.Client`. Each resource operation accepts a context from the startup
loader, constructs its request, checks status, closes the response body,
decodes JSON, validates the endpoint shape, and returns a contextual error.
The client timeout is 10 seconds per operation; the shared startup context
has a 15-second deadline. The loader cancels outstanding work on failure,
waits for both operations, and publishes only a complete validated snapshot.
Handlers use the immutable snapshot and make no outbound API calls.

Transport failure, cancellation/timeout, non-success status, unreadable body,
malformed JSON, and invalid content remain distinguishable in internal errors.
Browser responses never expose upstream bodies or internal diagnostics.

## Browser boundary

The route, query-parameter, validation, and status-code contract is in
[PRD §§8–11](PRD.md#8-routes). The URL query string is the search/filter
source of truth. `internal/web` validates browser input before creating
`groupie.Criteria`; catalogue operations receive validated criteria and
perform no blocking I/O.

## Shared deterministic data

The synthetic collection fixtures in [`testdata/`](../testdata/README.md)
cover catalogue cards, detail concerts, search/filter variation, an artist
with no concerts, duplicate IDs, and an invalid concert date. The server
itself always starts from the live API through `groupie.LoadCatalogue`; it
no longer serves a fixture catalogue.
