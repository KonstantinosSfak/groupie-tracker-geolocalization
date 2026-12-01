package web

import (
	"context"
	"io"
	"log"
	"net/http"
	"testing"

	"groupie-tracker/internal/groupie"
)

// fakeLocator stands in for the geocoder: it returns coords and err as set by
// the test and records how it was called, so no test needs a server.
type fakeLocator struct {
	coords  groupie.Coordinates
	err     error
	lastKey string
	calls   int
}

func (fake *fakeLocator) Locate(ctx context.Context, key string) (groupie.Coordinates, error) {
	fake.lastKey = key
	fake.calls++
	return fake.coords, fake.err
}

// fakeLocations stands in for the catalogue: its keys are the only locations
// the handler may pass to the geocoder.
type fakeLocations struct {
	keys []string
}

func (fake *fakeLocations) FilterOptions() groupie.FilterOptions {
	return groupie.FilterOptions{
		Locations: fake.keys,
	}
}

// G-H1: a catalogue key that the geocoder finds is answered with 200 and the exact JSON body.
func TestGeocodeReturnsCoordinates(t *testing.T) {
	locations := &fakeLocations{keys: []string{"nagoya-japan", "los_angeles-usa"}}
	locator := &fakeLocator{coords: groupie.Coordinates{Lat: 35.1815, Lon: 136.9066}}
	handler, err := NewGeocodeHandler(locations, locator, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewGeocodeHandler() error = %v", err)
	}

	response := get(t, handler, "/api/geocode?location=nagoya-japan")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("content type = %q, want %q", got, "application/json; charset=utf-8")
	}
	// Compared as a string, not decoded: field names, order and number format
	// are part of the contract with map.js.
	wantBody := `{"location":"nagoya-japan","label":"Nagoya, Japan","lat":35.1815,"lon":136.9066}`
	if got := response.Body.String(); got != wantBody {
		t.Errorf("body = %s, want %s", got, wantBody)
	}
	if locator.lastKey != "nagoya-japan" {
		t.Errorf("locator got key %q, want %q", locator.lastKey, "nagoya-japan")
	}
}
