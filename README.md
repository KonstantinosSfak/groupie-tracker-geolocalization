# Groupie Tracker

Go standard-library web application for browsing artists and their concert
locations and dates.

## Phase 0 preview

From the repository root, run:

```sh
go run ./cmd/groupie-tracker
```

The temporary server listens on `http://localhost:8080`. It renders a small
synthetic catalogue from `testdata/home.json`, serves assets under
`/static/`, and exposes `/healthz`. Artist detail, search, filters, and
suggestions are assigned to later feature phases. Production startup will
replace the fixture with a validated snapshot built from the API's
`/artists` and `/relation` collections.

The preview requires Go 1.27.1 or newer and uses no third-party packages.
Run the foundation tests with `go test ./...`.

Shared design and data contracts are in [the PRD](docs/PRD.md),
[the API contract](docs/api-contract.md), and
[the template contract](docs/template-contract.md). Spiros confirmed Kostis
and Aris's approval on 2026-09-19; shared contracts are frozen for feature work.
