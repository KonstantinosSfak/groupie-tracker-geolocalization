# Groupie Tracker

A Go web app for exploring bands and their concerts. Search and filter the
artists, open one, and follow its tour on an interactive map.

![Tour map for Queen: numbered pins joined by coloured arrows in date order](docs/images/tour-map.png)

Team project built at Zone01 Athens. The Go backend uses only the standard
library.

## Features

- **Artist catalogue** with statistics, search suggestions, and filters for
  years, number of members, and concert locations.
- **Artist pages** with the members, first album, and every concert stop.
- **Tour map** with a numbered pin for each location and a coloured arrow for
  each move between concerts, in date order. Click a stop to jump to its pin.
- **Clear error handling:** HTML error pages, panic recovery, request logging,
  security headers, and graceful shutdown.

## Run it

You need Go 1.27.1 or newer and an internet connection.

```sh
git clone https://github.com/KonstantinosSfak/groupie-tracker-geolocalization.git
cd groupie-tracker-geolocalization
go run ./cmd/groupie-tracker
```

Open <http://localhost:8080>, search for "Queen", and open the card to see the
map.

The first start looks up every concert location in the background, which takes
about 3–4 minutes. The results are saved in `geocache.json`, so later starts
don't repeat the lookups.

## How it works

1. **Load once.** At startup the server fetches the artists and their concerts
   from the Groupie Trackers API at the same time, with timeouts. It validates
   the data and joins it into a read-only catalogue. If anything fails, it logs
   the error and exits instead of serving incomplete data.
2. **Serve from memory.** Artist pages, search, and filters read only that
   catalogue and never call the API again.
3. **Find the coordinates.** The server asks OpenStreetMap's Nominatim for each
   location, at most one request per second, and caches the answers. Locations
   that a visitor is waiting for go first.
4. **Draw the tour.** JavaScript and Leaflet place the pins and draw the route,
   taking the short way across the Pacific. If a location can't be found, the
   page says so and the route skips it. Without JavaScript, the page still
   lists every stop.

## Routes

| Route | Purpose |
|---|---|
| `GET /` | Artist catalogue |
| `GET /artists/{id}` | Artist page with concerts and map |
| `GET /search` | Search and filters |
| `GET /api/search/suggestions?q=` | Search suggestions as JSON |
| `GET /api/geocode?location=<key>` | Coordinates of one concert location as JSON |
| `GET /healthz` | Health check |
| `GET /static/...` | CSS, JavaScript, and images |

## Project structure

```text
cmd/groupie-tracker/   starts and stops the server
internal/groupie/      API client, validation, catalogue, search, geocoder
internal/web/          routes, handlers, middleware, page data
web/                   HTML templates, CSS, JavaScript
docs/                  requirements, API contracts, design notes
```

## Tests

```sh
go test ./...
go test -race ./...
go vet ./...
```

The tests use local data and test servers, so they never call the live API or
Nominatim.

## Team

| Who | Main responsibility |
|---|---|
| Spiros | Artist catalogue, startup and data loading |
| Kostis | Artist pages, concert data, error handling, middleware |
| Aris | Search, filters, and suggestions |

Kostis later added the tour map and geocoding as an individual extension.

### How AI was used

For the tour map, Kostis used Claude as a mentor and reviewer, not as a code
generator. The rules are in [AGENTS.md](AGENTS.md): Claude explains each step,
asks questions, and reviews the result, while Kostis writes the implementation.
Claude also wrote the JSDoc comments in the JavaScript files, and made commits
and pushes after Kostis approved them. That is why some commits list it as a
co-author.

## More detail

- [Product requirements](docs/PRD.md)
- [API contract](docs/api-contract.md) and [template contract](docs/template-contract.md)
- [Map requirements](docs/geolocalization/prd.md), [architecture](docs/geolocalization/architecture.md), and [test cases](docs/geolocalization/golden_tests.md)

Map data © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors.
