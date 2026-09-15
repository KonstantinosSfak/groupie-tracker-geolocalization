# Task 02 — Kostis: Artist Detail and HTTP Reliability

## Depends on

- Task 00 contracts are approved.
- Development and handler tests use fakes and fixtures rather than waiting for
  Spiros's completed startup coordinator.

## Objective

Own the complete artist-detail flow, the concert-related API resources, and the
safe HTTP failure path.

## API responsibility

- Implement the `/dates` collection operation.
- Implement the `/relation` collection operation.
- Build contextual requests and own status, body, decoding, and validation
  behavior for both resources.
- Identify and document date-format differences and relationship structure.
- Test each operation independently with `httptest.Server`.
- Provide the reviewed operations to Spiros's startup coordinator.

The final rules for missing, orphaned, duplicated, or conflicting relationship
data must be agreed after the API investigation and recorded in the PRD.

## Vertical feature

Own the visitor flow from `GET /artists/{id}` through validation, artist lookup,
detail page-data preparation, and buffered rendering.

The page must show the artist image, name, members, creation year, first album,
and concert dates associated with locations. It must provide back navigation
and a controlled empty-concert state when allowed by the final data policy.

## Reliability responsibility

- Map malformed or non-positive IDs to `400`.
- Map valid missing IDs and unknown routes to `404`.
- Return `405` plus `Allow: GET` for unsupported methods on known routes.
- Render `400`, `404`, and `405` through base plus `client-error.html`.
- Keep `internal-error.html` standalone and free of internal diagnostics.
- Provide the minimal plain-text fallback if internal-error rendering fails.
- Implement panic recovery, security headers, and the agreed request logging
  behavior in separately owned middleware files.

## Presentation ownership

- `artist.html` and artist-specific CSS.
- `client-error.html`, `internal-error.html`, and error-specific CSS.
- No changes to the frozen `base.html` without team review.

## Required tests

- Dates and relations endpoint success and documented failure categories.
- Existing artist returns `200` with expected detail data.
- Malformed and non-positive IDs return `400`.
- Valid absent artist returns `404`.
- Unknown route returns `404`.
- Unsupported method returns `405` with the correct `Allow` header.
- Error HTML contains safe visitor text and no internal diagnostic.
- Normal templates use the correct base/page set.
- Internal-error rendering remains independent of the base.
- Panic recovery produces a controlled response where response commitment
  permits it.

## Integration points

- Supply dates and relations API operations to Spiros.
- Consume the stable artist lookup contract through a fake during handler
  development.
- Provide reviewed artist and error handler entry points for Spiros to register.

## Done when

- Dates and relations operations are deterministic and tested.
- Artist detail and all agreed client-error cases work without live API access
  in tests.
- The standalone internal-error path is verified.
- Spiros can integrate the API operations and handlers without changing their
  contracts.

