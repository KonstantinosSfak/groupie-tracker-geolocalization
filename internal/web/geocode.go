package web

import (
	"context"
	"encoding/json"
	"fmt"
	"groupie-tracker/internal/groupie"
	"log"
	"net/http"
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

		key := r.URL.Query().Get("location")
		coords, err := locator.Locate(r.Context(), key) // r.Context() ends when the visitor leaves, so the wait for the slot stops too
		if err != nil {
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
