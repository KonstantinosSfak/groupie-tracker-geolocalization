package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"groupie-tracker/internal/groupie"
	"log"
	"net/http"
	"slices"
)

// Locator turns a catalogue location key into coordinates. *groupie.Geocoder
// satisfies it; tests use a fake, so handler tests never reach Nominatim.
type Locator interface {
	Locate(ctx context.Context, key string) (groupie.Coordinates, error)
}

// LocationLister gives the catalogue's location keys, the only keys the
// handler passes on: the endpoint is not an open proxy to the geocoder.
type LocationLister interface {
	FilterOptions() groupie.FilterOptions
}

// geocodeResponse is the JSON body map.js reads; field names and order are
// part of that contract.
type geocodeResponse struct {
	Location string  `json:"location"`
	Label    string  `json:"label"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

// NewGeocodeHandler serves GET /api/geocode?location=<key> and answers with
// the key, its display label and its coordinates.
func NewGeocodeHandler(locations LocationLister, locator Locator, logger *log.Logger) (http.Handler, error) {
	if locations == nil || logger == nil || locator == nil {
		return nil, fmt.Errorf("geocode handler requires a location list, a locator and a logger")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Method first: a refused request must not reach the geocoder,
		// which would spend a Nominatim request and a cache write.
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}

		// Indexed, not Get: Get returns only the first value, so a repeated
		// location would pass unseen. The length check comes first so
		// values[0] is never read from an empty slice.
		values := r.URL.Query()["location"]

		if len(values) != 1 || values[0] == "" {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		key := values[0]

		// Not an open proxy: only exact catalogue keys reach the geocoder.
		// No case or space normalising; map.js always sends the exact key.
		if !slices.Contains(locations.FilterOptions().Locations, key) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		coords, err := locator.Locate(r.Context(), key) // r.Context() ends when the visitor leaves, so the wait for the slot stops too

		// No match is an answer, not a failure: 404 like an unknown key.
		// Any other error is the upstream's fault: 502, logged here, and the
		// body never carries the upstream error text.
		if errors.Is(err, groupie.ErrLocationNotFound) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		if err != nil {
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
			logger.Printf("the locations are : %s the error is : %v", key, err)
			return
		}
		body, err := json.Marshal(geocodeResponse{
			Location: key,
			Label:    locationLabel(key),
			Lat:      coords.Lat,
			Lon:      coords.Lon,
		})
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
	}), nil
}
