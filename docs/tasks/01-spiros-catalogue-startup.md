# Task 01 — Spiros: Catalogue and Startup

## Depends on

- Task 00 contracts are approved.
- Kostis and Aris provide their API operations before final production startup
  wiring; coordinator tests may use a fake until then.

## Objective

Own the complete catalogue-browsing path and the bounded concurrent startup
that creates the application's immutable data snapshot.

## API responsibility

- Implement the `/artists` collection operation.
- Build the request against configured client state and propagate context.
- Distinguish transport, timeout/cancellation, non-success status, body-read,
  malformed JSON, and invalid-content failures.
- Close the response body on every successful HTTP exchange.
- Validate artist data according to the reviewed API findings.
- Cover the operation with `httptest.Server` rather than the live API.

## Concurrency responsibility

- Coordinate the artists, locations, dates, and relations operations during
  startup.
- Start all four independently and collect one typed outcome from each.
- Propagate startup cancellation and avoid blocked or leaked goroutines.
- Reject partial results.
- Publish no snapshot until all required data is successfully validated.
- Explain the latency benefit, ownership, cancellation, and failure policy to
  Kostis and Aris during review.

Runtime refresh is not part of this task.

## Vertical feature

Own the visitor flow from `GET /` through catalogue lookup and page-data
preparation to buffered rendering of the foundation's home template set.

The home response must show all artists, total result count, available filter
options, accessible card links, and a controlled empty state.

## Additional ownership

- Immutable snapshot construction and publication.
- Startup configuration and dependency wiring.
- Central route integration after reviewed feature handlers are available.
- Explicit `http.Server` and agreed timeouts.
- `/healthz`.
- Signal handling and graceful shutdown.
- Startup and request metadata logging owned by this lifecycle, excluding raw
  query values.

## Required tests

- Artists endpoint success and each documented failure category.
- All four startup operations begin without relying on timing sleeps.
- One failed operation cancels or safely drains remaining work.
- Partial data cannot be published.
- Returned snapshot data cannot mutate stored state.
- Home returns `200`, correct content type, count, and cards.
- Empty catalogue behavior is controlled according to the final validation
  policy.
- Health behavior is correct after successful startup.
- Graceful shutdown respects its deadline.
- `go test -race ./...` reports no data races.

## Integration points

- Consume the dates/relations operations supplied by Kostis.
- Consume the locations operation supplied by Aris.
- Register reviewed handler entry points in the central route file.
- Do not change the frozen base or home template without team review.

## Done when

- A complete valid four-resource load produces one immutable snapshot.
- The listener cannot start with failed or partial data.
- `GET /` renders the catalogue through base plus home.
- Startup, handler, shutdown, and race tests pass.
- Kostis and Aris can explain the coordinator during review.

