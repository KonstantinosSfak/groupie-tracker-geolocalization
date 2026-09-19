# Foundation fixtures

These synthetic JSON files are deterministic test inputs. `artists.json` and
`relation.json` follow the observed collection shapes and share IDs 1–3.
They cover multiple members, a solo artist, shared concert locations, multiple
dates at one location, and a valid relation with no concerts. Search and filter
tests can use the names, years, members, and locations without calling the live
API.

`invalid-duplicate-artists.json` and `invalid-relation-date.json` isolate two
startup validation failures. Later tests can derive other invalid cases from
the valid fixtures without adding many near-identical files.

`home.json` is a temporary, server-ready catalogue preview for Phase 0. It
does not replace the API-derived snapshot planned for production startup.
