# Groupie Tracker — Product Requirements Document

## 1. Purpose

Groupie Tracker is a server-rendered web application for browsing artists and
their concert information. It consumes the Groupie Trackers API, combines the
artists and relation resources into an in-memory catalogue, and presents the
result through a responsive and accessible interface.

The project includes the main Groupie Tracker requirements, visualizations,
search, search suggestions, and filters. Geolocalization is outside the first
release.

This document also defines the architecture and team contracts required for
three developers to work in parallel with limited file overlap.

## 2. Goals

Visitors must be able to:

- Browse every available artist or band.
- Search by artist name, member, concert location, first-album date, or
  creation year.
- Narrow results using creation-year, first-album-year, member-count, and
  concert-location filters.
- Receive categorized suggestions while typing.
- Open an artist and view its members, history, and concert dates grouped by
  location.
- Use the application on mobile and desktop and with keyboard controls.
- Receive safe, understandable error responses.

The development team must demonstrate:

- Outbound HTTP with Go's standard library.
- JSON decoding and validation at an external boundary.
- Goroutine coordination, cancellation, and error propagation during startup.
- Data transformation across API, application, and presentation forms.
- A client-server request-response event through search suggestions.
- Deliberate HTTP routing, validation, status codes, and server lifecycle.
- Deterministic unit, handler, client, concurrency, and integration tests.
- Independent work and explainable architectural decisions.

## 3. Constraints

- The backend must be written in Go.
- Only Go standard-library packages may be imported.
- HTML must be rendered with `html/template`.
- The application must use the `/artists` and `/relation` collection resources.
- Browser input and upstream API responses are untrusted.
- Normal or invalid use must not crash the server.
- There is no database or persistent application state.
- There are no accounts, administrative pages, or state-changing user actions.
- The project runs from the repository root with Go 1.27.1 or newer.

## 4. Scope

### 4.1 Required in the first implementation

- Concurrent startup loading of artists and relations.
- A complete immutable in-memory snapshot.
- Artist catalogue.
- Artist detail view.
- Concert dates presented with their locations.
- Server-side text search.
- Categorized search suggestions.
- Creation-year filtering.
- First-album-year filtering.
- Member-count filtering.
- Concert-location filtering.
- Combined search and filtering.
- Responsive and accessible presentation.
- Controlled `400`, `404`, `405`, and `500` responses.
- Explicit HTTP client and server timeouts.
- Graceful shutdown.
- Automated tests that do not depend on the live API.

### 4.2 Future features

- Runtime refresh of the in-memory snapshot.
- Atomic replacement of a complete refreshed snapshot.
- Serving the previous valid snapshot after a failed refresh.
- Refresh retry, freshness, logging, and health policies.
- Cancellation of a background refresher during graceful shutdown.
- Geolocalization and map integration.
- Additional sorting or filtering discovered to be useful after the required
  release is stable.

Runtime refresh is deliberately excluded from the initial implementation. The
first release loads once during startup and requires a process restart to
obtain fresh API data.

## 5. External API

Base URL:

`https://groupietrackers.herokuapp.com/api`

Required collection resources:

- `/artists`
- `/relation`

The `/locations` and `/dates` resources were inspected during API
investigation but are not requested by the application. The relation resource
already associates concert locations with their dates. Each required collection
is requested once during startup. The two requests run concurrently under one
startup lifecycle. The server starts only after both requests have succeeded
and a complete snapshot has been validated and built.

### 5.1 API boundary responsibilities

Each API operation must own:

- Request construction against the configured base URL.
- Context propagation.
- HTTP client timeout behavior.
- Transport-error handling.
- Response-body closure.
- Non-success status rejection.
- Body reading and JSON decoding.
- Endpoint-specific structural validation.
- Errors containing useful internal context without leaking response bodies.

A successful network exchange is not sufficient. Transport success,
successful HTTP status, readable body, valid JSON, and usable content are
separate checks.

### 5.2 API investigation and remaining policy

Inspection found that artists and relations share artist IDs. Artist records
also contain per-artist URLs for locations, dates, and relations; production
joining uses collection record IDs rather than array positions or per-artist
requests. Inspected location and date records appeared to agree with relation
records despite different ordering. This does not establish a guarantee for
every record.

The validated snapshot requires matching artist and relation ID sets. Each
artist has one relation record, and each relation belongs to one artist.
Application concert data is derived from that relation's `datesLocations`
mapping of locations to date lists.

Every artist must have a usable ID, name, image, members, creation date, and
first-album date. Missing or invalid values in these fields invalidate the
startup snapshot. Concerts are the only artist-page information that may be
empty; the relation record itself is still required.

The API's `creationDate` is a year, not a full date. The `firstAlbum` value
must be nonempty and use `DD-MM-YYYY` formatting. Image reachability is not
checked during startup; a browser load failure displays a local placeholder
image styled for the site.

In the inspected dataset, relation IDs 1 through 52 all have at least one
`datesLocations` entry. The dataset does not establish how the API represents
an artist with no concerts: an empty object, `null`, or an absent field are
all unobserved. The application does not require one of these representations
for the no-concert case.

Each location-to-dates entry is valid only when the location contains at least
one non-whitespace character, its date list contains at least one value, and
every date is a valid calendar date in `DD-MM-YYYY` format. Invalid entries
invalidate the startup snapshot.

The exact transport structs and remaining validation rules must be derived
from the two required collection responses. The team must document:

- The common IDs connecting artists and relations.
- Duplicate IDs in either required collection invalidate the startup snapshot,
  even when duplicate records appear identical.
- A missing relation for an artist invalidates the startup snapshot.
- A relation without a matching artist invalidates the startup snapshot.
- Location normalization rules.
- An existing relation with no concert mappings is valid; the artist remains
  visible. This is application behavior, not an observed API guarantee.

No implementation should assume array positions establish relationships.
The relation resource supplies each concert location and its associated dates.

## 6. Application Architecture

The application has three external boundaries:

```text
Browser
   |
   | HTTP
   v
internal/web
   |
   | trusted catalogue operations
   v
internal/groupie
   |
   | HTTP during startup only
   v
Groupie Trackers API
```

Response data flows in the opposite direction:

```text
API JSON
   |
decoded transport data
   |
validated and combined application data
   |
immutable catalogue snapshot
   |
prepared page data
   |
html/template
   |
HTML response
```

### 6.1 Package structure

```text
groupie-tracker/
|-- cmd/
|   `-- groupie-tracker/
|       `-- main.go
|-- internal/
|   |-- groupie/
|   |   |-- API client and endpoint files
|   |   |-- startup loader
|   |   |-- snapshot and transformations
|   |   |-- search, filters, and suggestions
|   |   `-- tests
|   `-- web/
|       |-- server and route registration
|       |-- handlers and middleware
|       |-- page-data preparation
|       `-- tests
|-- testdata/
|-- web/
|   |-- templates/
|   |   |-- base.html
|   |   |-- home.html
|   |   |-- artist.html
|   |   |-- client-error.html
|   |   `-- internal-error.html
|   `-- static/
|       |-- css/
|       `-- js/
|-- docs/
|   `-- PRD.md
|-- go.mod
`-- README.md
```

Only necessary files should be created. Separate endpoint and feature files are
preferred where they reduce team merge conflicts; extra packages are not.

### 6.2 Responsibilities

`cmd/groupie-tracker` owns configuration, dependency construction, startup
ordering, signal handling, server start, and graceful shutdown. It contains no
search, joining, or rendering logic.

`internal/groupie` owns outbound API communication, transport decoding,
validation, transformation, joining, the immutable snapshot, artist lookup,
searching, filtering, suggestions, and filter-option discovery. It knows
nothing about templates or HTTP responses.

`internal/web` owns routes, browser-input validation, handlers, middleware,
safe page-data preparation, template execution, JSON responses, and mapping
application outcomes to HTTP statuses. Handlers never call the external API.

`web` contains HTML template sources and static browser assets. Templates do
not join, normalize, search, or filter data.

### 6.3 Model boundaries

The application distinguishes representations only where their guarantees
differ:

- API transport types represent untrusted JSON and remain inside
  `internal/groupie`.
- Application types represent validated artists, concerts, criteria,
  suggestions, and filter options.
- Page-data types live in `internal/web` and contain values ready to render.

Normal page-data types expose only the small shared layout data required by
`base.html`, such as a page title, in addition to their page-specific values.

There is no general `internal/model` package.

### 6.4 Catalogue contract

The web layer defines small handler-specific interfaces for the catalogue
behavior it consumes. Together they must support:

- Returning all artist summaries.
- Looking up one artist detail by positive ID.
- Applying validated combined search criteria.
- Returning categorized suggestions with a limit.
- Returning the available filter options.

The real immutable snapshot satisfies these interfaces. Handler tests use small
fakes, allowing HTTP behavior to be tested without API requests. In-memory
catalogue operations do not require a request context because they perform no
blocking external work.

The snapshot must not expose mutable internal slices or maps. Returned values
must be safe for callers to use without modifying shared catalogue state.

## 7. Startup and Data Lifecycle

Startup follows this order:

1. Read and validate stable configuration.
2. Parse all required templates.
3. Construct the outbound HTTP client.
4. Start the artists and relation collection operations concurrently.
5. Cancel remaining work when the startup lifecycle cannot succeed.
6. Wait for all operations and reject partial results.
7. Validate and combine the two resource sets.
8. Construct one immutable snapshot.
9. Construct handlers and register routes.
10. Start the HTTP listener.

The invariant is:

> The HTTP listener never starts unless templates are valid and a complete
> initial snapshot has been constructed successfully.

The Phase 0 development preview served a deterministic fixture catalogue
before the production API loader existed. Since Phase 2 (2026-10-03) the
server always starts from the API loader, and this invariant applies.

After publication, the snapshot is read-only. `net/http` serves requests
concurrently, but the initial release has no background refresh, cache writes,
or application-managed request-time goroutines.

## 8. Routes

| Method | Path | Input | Success response |
|---|---|---|---|
| `GET` | `/` | None | Full catalogue rendered with `home.html` |
| `GET` | `/artists/{id}` | Positive integer path ID | Artist rendered with `artist.html` |
| `GET` | `/search` | Search and filter query parameters | Results rendered with `home.html` |
| `GET` | `/api/search/suggestions` | `q` | JSON suggestion list |
| `GET` | `/static/...` | Known static path | CSS, JavaScript, or local asset |
| `GET` | `/healthz` | None | Plain-text `200` health response |

Known routes accept only `GET`. Unsupported methods return `405 Method Not
Allowed` with `Allow: GET`. Unknown routes and unmatched extra path segments
return `404 Not Found`.

## 9. Home Page

`home.html` defines the home-page content within the shared `base.html` layout.
It is prepared during the foundation and used by both `/` and `/search`.

Content order:

1. Site navigation and hero section.
2. Search bar and suggestion panel.
3. Filter button.
4. Filter dialog.
5. Active query/filter feedback and result count.
6. Artist-card grid or no-results state.
7. Footer.

The hero statistics describe the current matching artists. They show total
concert dates as shows, distinct concert locations as locations, distinct
countries, and the number of matching artists as bands. Search and filtering
update these statistics with the result set.

Each artist card includes an image with useful alternative text, artist name,
creation year, member count, and a keyboard-accessible link to its detail page.
First-album data remains available for search and filtering but is not shown
on catalogue cards.

### 9.1 Search and filter state

The URL query string is the authoritative state. JavaScript controls the dialog
and suggestions but does not own result generation.

The `/search` parameters are:

- `q`: optional search text.
- `creationMin` and `creationMax`: optional inclusive creation-year bounds.
- `albumMin` and `albumMax`: optional inclusive first-album-year bounds.
- `members`: repeatable selected member counts.
- `location`: repeatable selected location identifiers.

An empty query with no filters returns all artists. Returned pages preserve the
submitted query and selections. Reset returns to `/` and clears all criteria.

### 9.2 Text search

Text search covers:

- Artist or band name.
- Member name.
- Concert location.
- First-album date.
- Creation year.

Matching is case-insensitive, trims surrounding query whitespace, removes
duplicate artists by ID, and retains catalogue order. The maximum search length
is 100 Unicode characters.

### 9.3 Filters

Filters are required in the first implementation.

- Creation and first-album ranges have optional inclusive boundaries.
- Year sliders use bounds derived from the full initial catalogue. Untouched
  full-range handles are omitted from the query string by the browser script;
  active bounds remain named when their page state is rendered.
- Multiple member counts combine with OR.
- Multiple locations combine with OR.
- Different filter categories combine with AND.
- Text search combines with all filters using AND.
- Location filters display human-readable place and country labels but submit
  the original relation location key (for example, `los_angeles-usa`).
- Unknown options and invalid ranges produce `400 Bad Request`.
- Duplicate single-value parameters produce `400 Bad Request`.
- Repeated values are accepted only for documented multi-select parameters.

Filter options are derived once from the initial snapshot. Exact location
labels, grouping, and control presentation are finalized after the API
investigation establishes the number and structure of distinct locations.

### 9.4 Filter dialog

The filter button opens a dialog within `home.html`.

- Opening moves focus into the dialog.
- Escape and Cancel close it without applying changes.
- Apply submits search and filter state together to `/search`.
- Closing returns focus to the filter button.
- The page communicates the number of active filters.
- Closing the dialog does not unexpectedly erase selections.

### 9.5 Search suggestions

After at least two trimmed characters, the browser requests:

`GET /api/search/suggestions?q=<query>`

Each JSON suggestion contains:

- `label`
- `category`

Categories, in deterministic priority order, are:

1. `artist/band`
2. `member`
3. `location`
4. `first album`
5. `creation date`

Labels are alphabetical within each category. Suggestions are deduplicated by
normalized category and label and limited to 10 overall.

Selecting any suggestion places its label in the search field and submits the
existing `/search` form, including selected filters. Suggestions do not route
directly to an artist page and do not require an artist ID.

Browser behavior must:

- Debounce typing requests.
- Cancel or ignore obsolete responses.
- Expose useful loading and empty states.
- Support Up, Down, Enter, and Escape.
- Use appropriate combobox and listbox semantics.
- Leave ordinary form submission usable when suggestions fail or JavaScript is
  disabled.

## 10. Artist Detail Page

`artist.html` defines artist-page content within the shared `base.html` layout
and shows:

- Back navigation.
- Artist image and name.
- Members.
- Creation year.
- First-album date.
- Concert dates grouped by location.
- Human-readable concert cards: show the place and country as separate visual
  parts, and format each concert date for display (for example, `los_angeles-usa`
  appears as `Los Angeles` and `USA`, with `20-08-2019` shown as
  `Aug 20, 2019`).
- Order concert-location cards by the earliest concert date at each location.
- Show multiple dates within a concert-location card in chronological order.
- Calculate the artist's show count as the total number of concert date entries
  across all locations, not the number of location cards.
- A clear empty state when the artist's relation contains no concerts.

The handler validates the path ID, looks up prepared application data, prepares
page data, and renders. It does not perform outbound HTTP or join raw API
structures.

## 11. Validation and Error Contract

| Situation | Response |
|---|---:|
| Malformed or non-positive artist ID | `400 Bad Request` |
| Valid positive artist ID not present | `404 Not Found` |
| Unknown route or static resource | `404 Not Found` |
| Unsupported method on a known route | `405 Method Not Allowed` |
| Invalid or excessive search/filter input | `400 Bad Request` |
| Suggestion query shorter than two characters | `200 OK` with an empty list |
| Template or unexpected internal failure | `500 Internal Server Error` |
| Initial API loading failure | Log and terminate before listening |

`client-error.html` uses the shared base layout to render safe `400`, `404`, and
`405` pages with the real status, a short title, a plain-language explanation,
and a recovery link. `internal-error.html` is a complete standalone document
that renders a generic `500` without internal details.

HTML is rendered into a buffer before status and body are committed. If normal
rendering fails, the server attempts the internal-error page. If that also
fails, it sends a minimal plain-text `500` fallback.

Lower layers describe failures. The web layer selects HTTP status and safe
visitor messaging. Logs may contain wrapped diagnostic context but never stack
traces, filesystem paths, upstream bodies, or raw search input in browser
responses.

Because the initial release performs no request-time API calls, upstream API
failures are startup failures rather than request-time `502`, `503`, or `504`
responses. Those statuses must be reconsidered when runtime refresh is added.

## 12. Templates and Static Assets

Templates and assets remain on the filesystem rather than being embedded. The
application is run from the repository root. Templates are parsed once at
startup and retained in memory.

```text
web/
|-- templates/
|   |-- base.html
|   |-- home.html
|   |-- artist.html
|   |-- client-error.html
|   `-- internal-error.html
`-- static/
    |-- css/
    |   |-- common.css
    |   |-- home.css
    |   |-- artist.css
    |   `-- error.css
    `-- js/
        |-- suggestions.js
        `-- filters.js
```

`base.html` owns only the shared document shell: metadata, common stylesheet
references, header, navigation, main-content position, and footer. Search,
filters, cards, artist information, and error messages remain in page-specific
templates.

Templates are parsed into separate sets during startup:

- Base plus home.
- Base plus artist.
- Base plus client error.
- Standalone internal error.

Separate sets prevent identically named page blocks from replacing one another
through global parsing order. Handlers select a fixed pre-parsed set; request
data never selects a template filename.

The internal-error template deliberately does not use the base. If normal
layout execution fails, the application retains an independent HTML recovery
path followed by a minimal plain-text `500` fallback.

Static routing exposes only `web/static`. Browser-controlled paths cannot be
used to access files outside that directory.

Artist images are not proxied or downloaded. Browsers load validated API image
URLs directly. If an image cannot be loaded, the page displays a local
site-styled placeholder.

## 13. Accessibility and Responsive Design

- The layout works without horizontal page scrolling from approximately 320 px
  through desktop widths.
- Images have meaningful alternative text.
- Form controls have visible labels.
- Focus states are visible.
- Every interactive control is keyboard accessible.
- Information does not rely on color alone.
- Contrast remains readable.
- Heading hierarchy is logical.
- The filter dialog manages focus and closing predictably.
- Search suggestions expose selected state and suitable ARIA relationships.
- Search remains functional as an ordinary form without JavaScript.
- Loading, results, empty results, active criteria, and errors provide clear
  feedback and recovery actions.

## 14. Server Lifecycle and Middleware

Initial configuration:

| Setting | Value | Reason |
|---|---:|---|
| Outbound HTTP client timeout | 10 seconds | Bound each API operation |
| Overall startup-load timeout | 15 seconds | Bound the two-operation startup |
| `ReadHeaderTimeout` | 5 seconds | Limit slow header delivery |
| `ReadTimeout` | 10 seconds | Bound complete request reading |
| `WriteTimeout` | 15 seconds | Bound response writing |
| `IdleTimeout` | 60 seconds | Limit inactive keep-alive connections |
| Graceful-shutdown deadline | 5 seconds | Allow active requests to finish |

The application uses an explicit `http.Server`, listens on `:8080` by default,
handles interrupt and termination signals, stops accepting new requests during
shutdown, and allows active requests to finish until the deadline.

Only middleware with a concrete responsibility is included:

- Request logging: method, route, status, response size, and duration.
- Panic recovery: log the failure and return a safe `500` where possible.
- Basic security headers.
- Consistent method enforcement.

Logs go to standard error. Full query strings and search terms are not logged by
default. Sessions, authentication, CSRF middleware, and application rate limits
are unnecessary for the initial read-only application.

`/healthz` returns `200` once the server is running because startup cannot
complete without valid templates and an initial snapshot.

## 15. Testing Strategy

### 15.1 API client tests

Use `httptest.Server`; never make the normal test suite depend on the live API.
Cover success, non-success status, malformed JSON, empty body, timeout,
cancellation, and endpoint-specific invalid data.

### 15.2 Concurrent loader tests

Verify that both operations start, cancellation reaches outstanding work,
partial results are rejected, and only a complete result is published. Prove
concurrent start with synchronization signals rather than timing sleeps.

### 15.3 Catalogue tests

Cover snapshot construction, ID lookup, resource relationships, duplicate and
missing data policy, immutable returns, search normalization, filter
combinations, result deduplication, suggestion categories, deterministic order,
and limits.

### 15.4 Handler tests

Use fake catalogue implementations and `httptest` recorders. Cover route and
method behavior, validation, status codes, headers, HTML/JSON content types,
preserved state, safe error content, and the selected template.

### 15.5 End-to-end server tests

Use a fake upstream API and an `httptest` application server for a small number
of complete flows:

- API JSON becomes catalogue cards.
- Search and filters produce expected cards.
- An artist card resolves to its detail page.
- Invalid input produces a controlled error.

### 15.6 Browser checklist

Manually verify filter-dialog focus and controls, suggestion keyboard behavior,
obsolete response handling, mobile layout, JavaScript-disabled search, and all
loading, empty, and error states.

### 15.7 Quality commands

```text
gofmt -l .
go test ./...
go test -race ./...
go vet ./...
```

## 16. Team Workflow

Detailed implementation cards:

- [Task 00 — Shared Foundation](tasks/00-foundation.md)
- [Task 01 — Spiros: Catalogue and Startup](tasks/01-spiros-catalogue-startup.md)
- [Task 02 — Kostis: Artist Detail and HTTP Reliability](tasks/02-kostis-artist-reliability.md)
- [Task 03 — Aris: Search, Filters, and Suggestions](tasks/03-aris-discovery.md)

### 16.1 Phase 0 — Foundation contract

Owner: **Spiros**

The foundation establishes:

- Module and directory structure.
- API client configuration contract.
- Application and page-data contracts.
- Catalogue behavior contract.
- Route, query, and error contracts.
- Shared test fixtures.
- Shared `base.html` layout contract.
- Complete `home.html` and stable browser hooks.
- The separate template-set parsing contract, demonstrated with base plus home.
- Common CSS.
- A minimal compiling server and green test baseline.

Spiros confirmed Kostis and Aris's approval on 2026-09-19. The Phase 0 shared
contracts are frozen for feature work; later shared changes require team review.

### 16.2 Phase 1 — Parallel API work

| Developer | Phase 1 ownership |
|---|---|
| Spiros | `/artists` and the two-operation concurrent coordinator |
| Kostis | `/relation` |
| Aris | Discovery logic using the joined catalogue |

Each required resource operation lives in a separate source file and has independent
`httptest.Server` coverage. Spiros may test the coordinator against a fake API
operation contract before all concrete operations are merged.

### 16.3 Phase 2 — Startup integration

Spiros integrates the two API operations, completes snapshot construction,
wires dependencies and routes, verifies cancellation and failure behavior, and
runs the race detector. This creates the baseline for vertical feature work.

Status (2026-10-03): done. `groupie.LoadCatalogue` runs both operations
concurrently, cancels on the first failure, joins by ID, and returns an
immutable `Catalogue`; `web.NewHandler` registers every route behind the
middleware chain; `main.go` adds signal handling and graceful shutdown.

### 16.4 Phase 3 — Vertical feature work

#### Developer 1 — Spiros: catalogue and startup

Owns:

- `GET /` catalogue flow.
- Artists API operation.
- Concurrent startup coordinator.
- Snapshot publication.
- Application wiring.
- Central route integration.
- Explicit server lifecycle, health, and graceful shutdown.
- Catalogue, loader, concurrency, and startup tests.

#### Developer 2 — Kostis: artist detail and reliability

Owns:

- Relation API operation.
- Artist lookup and concert transformation.
- `GET /artists/{id}`.
- Artist page data and `artist.html`.
- Base-backed client-error template and standalone internal-error template.
- Method handling, recovery, security headers, and request logging.
- Artist and error CSS.
- Detail, endpoint, error, and middleware tests.

#### Developer 3 — Aris: discovery

Owns:

- Location-based search and filter behavior using relation data.
- Search, filter, and suggestion logic.
- Filter-option generation.
- `GET /search`.
- `GET /api/search/suggestions`.
- Search/filter page-state preparation.
- Suggestion and filter-dialog JavaScript.
- Home search/filter CSS.
- Search, filter, suggestion, endpoint, handler, and browser checks.

### 16.5 Shared integration rules

- `base.html` and `home.html` are completed in the foundation and then treated
  as stable shared contracts.
- Spiros owns the central startup and route-registration files during parallel
  work.
- Other developers expose reviewed handler entry points rather than editing the
  central integration files independently.
- Changes to frozen shared contracts require team review.
- Each branch must compile, be formatted, and pass its relevant tests.
- Main remains runnable and does not accept merges with failing tests.
- Final integration, accessibility review, README, and demonstration are shared
  tasks.

## 17. Delivery Milestones

### Milestone 1 — Foundation

Completion conditions:

- Project structure and contracts exist.
- `base.html`, `home.html`, their separate parsing contract, and shared fixtures
  are agreed.
- Minimal server starts from the repository root.
- `go test ./...` passes.

### Milestone 2 — API and startup

Completion conditions:

- Both required resources have deterministic client tests.
- The two startup operations run concurrently.
- API data is validated and combined into one immutable snapshot.
- Failed or partial loading prevents server startup.
- Cancellation and race checks pass.

### Milestone 3 — Main browsing

Completion conditions:

- `/` displays all artist cards.
- `/artists/{id}` displays artist and concert information.
- Invalid and missing IDs produce the agreed responses.
- Error pages and middleware behave correctly.

### Milestone 4 — Search, filters, and suggestions

Completion conditions:

- All five text-search categories work.
- All four required filter categories work.
- Search and filters combine correctly.
- Suggestions are categorized, limited, and keyboard accessible.
- Normal search works without JavaScript.

### Milestone 5 — Visualization and hardening

Completion conditions:

- Mobile and desktop layouts are usable.
- Accessibility and manual-browser checks pass.
- Important failure paths are demonstrated.
- All quality commands pass.
- README and final project documentation are complete.

## 18. Acceptance Criteria

The first release is accepted when:

- Only Go standard-library packages are used by the backend.
- `go run ./cmd/groupie-tracker` starts the application from the repository
  root when the API and required files are valid.
- The artists and relation collection resources are requested concurrently
  during startup.
- Partial, malformed, failed, or timed-out startup data cannot become the
  active snapshot.
- Every artist is available through the catalogue.
- Artist detail pages display members, history, and correctly associated
  concert information.
- Search covers all five required categories and is case-insensitive.
- Creation year, album year, member count, and location filters work and combine
  with search.
- Suggestions are fetched from the Go server, categorized, deduplicated, and
  limited.
- The same `home.html` renders the full catalogue and search/filter results.
- Home, artist, and client-error content use independently parsed template sets
  built from the shared base.
- The internal-error template remains independent of the shared base.
- Search works without JavaScript.
- The filter dialog and suggestion panel are keyboard accessible.
- The layout is usable on mobile and desktop.
- Malformed IDs return `400`; valid missing IDs return `404`.
- Unknown routes return `404`; unsupported methods return `405` with `Allow`.
- Internal failures return a safe `500` and do not expose diagnostics.
- Templates are parsed during startup and normal HTML is buffered before write.
- The server shuts down gracefully.
- Automated tests do not depend on the live API.
- `go test ./...`, `go test -race ./...`, and `go vet ./...` pass.
- Spiros, Kostis, and Aris can explain their feature flow and the shared API
  concurrency design.

## 19. Definition of Done

A task or feature is done only when:

- Its agreed behavior and failure cases are implemented.
- Boundary validation is present.
- Relevant deterministic tests pass.
- Go code is formatted and vetted.
- No data race is introduced.
- Another developer has reviewed it.
- Shared contracts and documentation are updated when intentionally changed.
- It merges without unresolved conflicts.
- The complete application remains runnable.

## 20. Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Live API unavailable at startup | Enforce timeouts, return contextual startup errors, and use local fixtures in tests |
| One concurrent request fails | Cancel outstanding work and reject the entire partial load |
| API relationships are misunderstood | Complete and document the API investigation before fixing join rules |
| Goroutine or channel leak | Give every operation an owned result path, propagate cancellation, and use deterministic concurrency tests |
| Snapshot is mutated after publication | Keep state private and return values that cannot mutate stored slices or maps |
| Search and filters diverge | Apply one validated combined-criteria operation inside `internal/groupie` |
| Shared templates become merge hotspots | Complete and freeze `base.html` and `home.html` in the foundation; coordinate later changes |
| One page block replaces another during parsing | Parse each base/page combination into a separate named template set |
| Shared layout failure breaks the `500` page | Keep `internal-error.html` standalone with a plain-text fallback |
| Location controls become too large | Inspect distinct values before finalizing grouping and presentation |
| Suggestions arrive out of order | Cancel or ignore obsolete browser requests |
| Template failure produces a partial `200` | Parse at startup and buffer HTML before committing the response |
| Runtime refresh expands scope | Keep it documented as a future feature until the initial release is stable |
