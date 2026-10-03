# Groupie Tracker

Go standard-library web application for browsing artists and their concert
locations and dates.

## Running

From the repository root, run:

```sh
go run ./cmd/groupie-tracker
```

At startup the server fetches the API's `/artists` and `/relation`
collections concurrently (10-second timeout per request, 15-second overall
deadline), validates them, joins artists to relations by ID, and builds an
immutable catalogue snapshot. If templates, either request, validation, or
the join fails, the server logs the error and exits without listening.
Request handlers read only the snapshot and never call the API.

Once loaded, it listens on `http://localhost:8080`:

| Route | Purpose |
|---|---|
| `GET /` | Artist catalogue with statistics and filter dialog |
| `GET /artists/{id}` | Artist detail with concert locations and dates |
| `GET /search` | Search text and filters (years, member counts, locations) |
| `GET /api/search/suggestions?q=` | JSON search suggestions |
| `GET /healthz` | Health check |
| `GET /static/...` | CSS, JavaScript, and images |

Unknown pages, wrong methods, and invalid input get HTML error pages. Every
response passes through request logging (stderr), security headers, and
panic recovery. `Ctrl-C` shuts the server down gracefully.

Requires Go 1.27.1 or newer; standard library only.

## Checks

```sh
go test ./...
go test -race ./...
go vet ./...
gofmt -l .
```

Tests use local fixtures and `httptest` servers; they never call the live API.

Shared design and data contracts are in [the PRD](docs/PRD.md),
[the API contract](docs/api-contract.md), and
[the template contract](docs/template-contract.md). Spiros confirmed Kostis
and Aris's approval on 2026-09-19; shared contracts are frozen for feature work.
The `ActiveFilters` template change was reviewed and approved on 2026-10-03.
