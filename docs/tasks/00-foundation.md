# Task 00 — Shared Foundation

Status: complete. Spiros confirmed both required reviewers' agreement on
2026-09-19; the foundation checks and local HTTP preview passed.

## Owner and reviewers

- Owner: Spiros
- Required reviewers: Kostis and Aris

## Objective

Create the stable contracts and presentation shell from which the three feature
branches can work independently. This task must not pre-implement the feature
work assigned to Kostis or Aris.

## Deliverables

- Required project directories.
- API client configuration contract: base URL, HTTP client, contexts, and
  timeout ownership.
- Provisional transport and application type boundaries based on inspected API
  responses.
- Catalogue behavior contract used by web handlers and their test fakes.
- Route, query-parameter, validation, and status-code contracts from the PRD.
- Shared deterministic data in `testdata/`.
- A temporary root-page preview backed by deterministic fixture data; it is
  replaced by the validated API snapshot during startup integration.
- `base.html` containing only the common document shell.
- `home.html` containing the hero, search, filter dialog, feedback, card grid,
  and empty state.
- Stable field names, element identifiers, and browser hooks needed by the
  search and filter scripts.
- A reviewed presentation-data contract for the normal and error templates.
- Common CSS and agreed feature-specific stylesheet locations.
- A template-loader contract in which every normal page receives its own
  base-plus-page set, demonstrated by the base-plus-home set.
- Minimal server and test baseline that compile before feature work begins.

The base and home templates form one page set, with the document shell in
`base.html` and the home-specific content in `home.html`. The foundation
tests must keep that boundary intact as the prototype becomes server-rendered.

## Template contract

- `base.html` owns metadata, common styles, header, navigation, the content
  position, and footer.
- `home.html` owns all home-specific content.
- Page templates with the same block names are never parsed into one global
  template set.
- The common page-data contract stays small, initially requiring only values
  genuinely shared by normal pages.
- `internal-error.html` remains independent of `base.html`.
- Templates are parsed during startup and handlers render into a buffer.

## Required tests and checks

- Missing or invalid required templates cause a startup error.
- The base-plus-home set resolves to the intended page content.
- A test or reviewable contract establishes that later page definitions will
  be parsed into separate sets rather than one global set.
- Dynamic fixture strings are escaped by `html/template`.
- The minimal home response is controlled and successful.
- `gofmt -l .`, `go test ./...`, and `go vet ./...` pass.

## Review gate

Kostis and Aris must confirm that:

- Their page data can fit the agreed template contract.
- Aris has all required search/filter hooks in `home.html`.
- Kostis can create the artist and client-error pages without changing the
  base.
- Shared fixture data covers catalogue, detail, search, filter, and failure
  cases.

Spiros confirmed on 2026-09-19 that Kostis and Aris agree with the Phase 0
contracts. `base.html`, `home.html`, route names, field names, and shared types
are frozen. Later changes require team review.

## Done when

- The repository starts from the root with the minimal server.
- The foundation tests pass without the live API.
- Both reviewers approve the contracts.
- Each developer can begin their API and feature work without editing another
  developer's owned files.
