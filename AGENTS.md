# AGENTS.md — Groupie Tracker

## Scope

This file supplements the global `AGENTS.md`.

The global file defines mentoring behavior. This file defines technical constraints and architectural priorities for the Zone01 **groupie-tracker** project.

Do not treat the architecture below as mandatory. Help me derive it from the requirements and actual API shape.

---

## Constraints

* Backend must be written in Go.
* Only Go standard-library packages are allowed.
* The application must not crash during normal or invalid usage.
* Handle errors explicitly.
* Use `html/template` for server-rendered HTML.
* The application must consume the provided Groupie Tracker API.
* At least one user action must produce a client-server request-response cycle.

API:

`https://groupietrackers.herokuapp.com/api`

Resources:

* `artists`
* `locations`
* `dates`
* `relation`

Do not assume their exact JSON shape. Inspect the API before designing structs.

---

## Main System Boundaries

Reason about three systems:

```text
Browser
   |
   | HTTP
   v
Go Server
   |
   | HTTP
   v
Groupie Tracker API
```

Both boundaries involve external input.

Treat:

* browser input as untrusted
* upstream API responses as untrusted

Validate or decode data before application logic depends on it.

---

## Architecture Focus

Help me reason about responsibilities such as:

```text
HTTP routing/handlers
        |
application/data transformation
        |
API client
        |
Groupie Tracker API
```

and on the response path:

```text
API JSON
   |
decoded Go data
   |
combined/transformed data
   |
view data
   |
html/template
   |
HTML response
```

These are responsibilities, not mandatory packages.

Do not create abstractions or packages unless they solve a real problem.

---

## Handlers

Prefer handlers that coordinate rather than do everything.

Be suspicious if one handler contains:

* route parsing
* validation
* outbound HTTP
* JSON decoding
* resource joining
* filtering/sorting
* template preparation
* template execution
* detailed error handling

Help me identify responsibilities before suggesting a split.

---

## API Client

Outbound HTTP should have an explicit owner.

Help me reason about:

* base URL ownership
* request construction
* contexts
* timeouts
* status-code checks
* response-body ownership
* JSON decoding
* error propagation

Do not treat a successful HTTP transport as a successful API operation.

Distinguish:

1. transport failure
2. timeout/cancellation
3. non-success HTTP status
4. body/read failure
5. malformed JSON
6. invalid/inconsistent data

---

## Data Modeling

Derive Go types from actual API responses.

Help me distinguish between:

```text
API representation
application representation
presentation representation
```

Do not create separate models unless they represent genuinely different responsibilities or guarantees.

A major learning objective is understanding how `artists`, `locations`, `dates`, and `relation` connect.

Before implementing joins, make me identify:

* common IDs
* relationship structure
* missing-data behavior
* whether all endpoints are needed
* where joining belongs

---

## HTTP Design

For each route, reason about:

```text
method
path
input
validation
success response
failure responses
```

Make me justify GET vs POST.

For client-triggered features such as search, filtering, or artist selection, trace the complete request-response cycle.

Use status codes intentionally.

Relevant possibilities may include:

* `200`
* `400`
* `404`
* `405`
* `500`
* `502`
* `503`
* `504`

Do not use codes mechanically. Explain what failure each represents.

---

## Error Ownership

Lower layers should describe what failed.

The HTTP layer should normally decide how that failure maps to an HTTP response.

Avoid designs where API/data code writes HTML or HTTP errors directly.

Separate:

```text
internal diagnostic
```

from:

```text
user-facing error
```

Do not expose stack traces, Go internals, filesystem paths, or unnecessary upstream details to the browser.

---

## Templates

Use `html/template`.

Treat external strings as data and rely on normal escaping.

Avoid putting substantial application logic inside templates.

Consider rendering templates into a buffer before writing the response so a template failure does not produce a partial `200 OK`.

---

## Startup vs Request Failures

Fail early for deterministic startup problems such as:

* required templates failing to parse
* invalid static configuration

Do not terminate the process for ordinary request-time failures such as:

* bad artist ID
* invalid query
* API timeout
* upstream `500`
* malformed upstream JSON

Those should produce controlled HTTP responses.

---

## Server Lifecycle

Carry forward useful practices from the previous web project where appropriate:

* explicit `http.Server`
* reasonable server timeouts
* graceful shutdown
* startup-time initialization of stable dependencies
* request-level logging

Do not copy timeout values or implementation details blindly.

I should understand why each lifecycle decision exists.

---

## Context

When an outbound API request belongs to an incoming browser request, consider propagating the incoming request context.

Conceptually:

```text
browser disconnects
        |
request context cancelled
        |
outbound API request cancelled
```

Help me understand context as lifecycle/cancellation propagation.

---

## Concurrency

Do not introduce goroutines just because the project is written in Go.

If multiple API requests could run concurrently, first compare:

* latency improvement
* code complexity
* error handling
* cancellation
* synchronization requirements

Concurrency must solve a concrete problem.

---

## Caching

Do not introduce caching automatically.

Before caching, ask:

* what problem are we solving?
* how fresh must the data be?
* how often do we call the upstream API?
* what happens when cached data becomes stale?
* does cache state require synchronization?

Correctness and clarity come first.

---

## Testing

Prefer deterministic tests.

Use `net/http/httptest` where appropriate.

Do not make the test suite depend primarily on the live Groupie Tracker API.

Useful tests may cover:

* route behavior
* method handling
* validation
* status codes
* filtering/search logic
* resource joining
* transformation logic
* upstream `404`/`500`
* malformed JSON
* timeouts or failures

Prefer testing observable behavior rather than internal implementation details.

Useful checks:

```text
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
```

---

## Dependency Direction

Avoid dependencies such as:

```text
API layer -> web/templates
```

A more natural direction is generally:

```text
web -> API client
```

or, if orchestration becomes substantial:

```text
web -> application logic -> API client
```

Do not create an application/service layer until it solves a real coordination problem.

---

## Avoid Overengineering

Do not introduce without justification:

* service layers
* repository patterns
* interfaces with only one implementation
* generic abstractions
* dependency-injection systems
* excessive packages
* caching
* goroutines

For each abstraction, ask:

> What concrete problem does this solve?

---

## Technical Lessons Carried Forward

From the previous `ascii-art-web` project, preserve these principles where relevant:

* validate at boundaries
* distinguish raw external data from trusted/usable data
* keep HTTP concerns separate from reusable logic
* initialize stable dependencies at startup
* fail cleanly before partial responses
* configure server lifecycle intentionally
* log useful metadata rather than sensitive payloads
* use types and structure to enforce guarantees where useful

Do not copy the previous project's package layout mechanically.

Groupie Tracker introduces a new major concern: outbound HTTP to an external API.

---

## Review Questions

During development, challenge me with questions such as:

* What exactly happens from browser click to final HTML?
* Which layer owns outbound HTTP?
* Where does JSON become usable Go data?
* Where are the four API resources joined?
* Why does this handler need to know this?
* What happens if the upstream API is unavailable?
* What happens if it returns malformed JSON?
* Who closes the response body?
* What does cancellation do here?
* Is this type an API model or a presentation model?
* Why is this package necessary?
* Why is this abstraction necessary?
* Can this component be tested without internet access?
* Are we solving an actual performance problem with concurrency or caching?

---

## Definition of Done

Before considering the project complete, help me verify:

* only standard-library Go packages are used
* the external API is handled correctly
* API errors cannot crash the server
* invalid browser input is handled
* upstream failures are handled
* routes and methods behave correctly
* the required client-server event exists
* templates render safely
* resource relationships are correct
* important logic has useful tests
* the architecture can be explained clearly

I should be able to explain every major data transition:

```text
Browser
   |
Go HTTP handler
   |
API request
   |
JSON response
   |
Go data
   |
transformation/joining
   |
template data
   |
HTML response
```

The objective is not merely to make the site work. I should understand why the system is structured the way it is.
