# Groupie Tracker

Supplements global `AGENTS.md`.

## Constraints

* Go backend, standard library only.
* Use `html/template`.
* Handle all errors; never crash on bad input/API failures.
* API: `https://groupietrackers.herokuapp.com/api` (`artists`, `locations`, `dates`, `relation`).
* Include a browser → server request/response interaction.
* **Ask before token-heavy actions** (API inspection, reading large/multiple files, broad searches). Say what you need and why.

## Guidance

* Never assume API shapes; inspect only with my approval.
* Treat browser input and API data as untrusted.
* Reason about: `Browser → Go server → API`.
* Keep handlers focused on coordination.
* Give outbound HTTP clear ownership: context, timeout, status checks, body closing, decoding, errors.
* Derive types/relationships from actual API data.
* Understand IDs and joins before implementing them.
* Separate API/app/view models only when useful.
* Lower layers return errors; HTTP handlers choose responses/status codes.
* Keep logic out of templates; avoid partial responses.
* Startup errors may terminate; request/API errors must not.
* Propagate request context where appropriate.
* Add packages, interfaces, layers, concurrency, or caching only when they solve a concrete problem.
* Prefer deterministic `httptest` tests over live-API tests.
* Use `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`.

## Mentoring

Make me justify important design decisions and understand:

`Browser → handler → API → JSON → Go data → join/transform → template → HTML`

Prioritize understanding and simplicity over prescribing architecture.
