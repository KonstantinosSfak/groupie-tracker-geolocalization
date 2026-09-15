# Task 03 — Aris: Search, Filters, and Suggestions

## Depends on

- Task 00 contracts are approved.
- Development uses stable fixtures, a fake catalogue, and the frozen home
  template contract rather than waiting for the production startup loader.

## Objective

Own the complete discovery experience: location API work, server-side search
and filters, JSON suggestions, and accessible browser interaction.

## API responsibility

- Implement the `/locations` collection operation.
- Build the contextual request and own status, body, decoding, and validation
  behavior.
- Inspect and document distinct location values and normalization needs.
- Recommend the exact location-filter grouping after measuring the real data.
- Test the operation with `httptest.Server`.
- Provide the reviewed operation to Spiros's startup coordinator.

## Server-rendered discovery flow

Own `GET /search` from raw query parsing through validation, combined catalogue
criteria, home page-data preparation, and buffered rendering of base plus home.

Required behavior:

- Search across artist, member, location, first-album date, and creation year.
- Apply required creation-year, album-year, member-count, and location filters.
- Combine categories with AND and selections within a category with OR.
- Preserve query and filter selections.
- Show result count, active criteria, cards, and no-results state.
- Return `400` for invalid, unknown, duplicate, or excessive input according to
  the route contract.
- Reset all state by returning to `/`.

## Suggestion flow

Own `GET /api/search/suggestions` and its browser behavior.

- Begin after two trimmed characters.
- Return only `label` and `category`.
- Use the agreed category priority and alphabetical within-category ordering.
- Deduplicate by normalized category and label.
- Limit the combined result to 10.
- Return JSON with the correct content type.
- Selecting a suggestion submits the existing search form with current filters.
- Debounce requests and cancel or ignore obsolete responses.
- Preserve ordinary form behavior if JavaScript or suggestions fail.

## Presentation ownership

- Search and filter page-data preparation.
- `suggestions.js` and `filters.js`.
- Home search/filter feature CSS.
- Keyboard behavior, focus handling, combobox/listbox semantics, and filter
  dialog behavior.
- The foundation's `home.html` is consumed as a contract; structural changes
  require team review.

## Required tests and checks

- Locations endpoint success and documented failure categories.
- Table-driven search coverage for all five categories and normalization.
- Inclusive ranges and every filter category.
- OR within repeated filters and AND across categories.
- Search combined with filters.
- Duplicate-result removal and stable order.
- Suggestion categories, deduplication, ordering, minimum length, and limit.
- Search handler state preservation and `400` behavior.
- Suggestion JSON schema and content type.
- Manual keyboard, dialog-focus, obsolete-response, mobile, and
  JavaScript-disabled-search checks.

## Integration points

- Supply the locations operation to Spiros.
- Consume the stable snapshot/query contract and foundation page-data contract.
- Provide reviewed search and suggestion handler entry points for Spiros to
  register.
- Request team review before changing `base.html` or `home.html`.

## Done when

- Location loading is tested without the live API.
- Search and all required filters work independently and together.
- Suggestions satisfy their JSON, ordering, accessibility, and failure
  contracts.
- Spiros can register the handlers without changing their public contract.

