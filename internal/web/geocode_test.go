package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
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

// G-H9: a method other than GET is refused with 405 before anything else, and
// the geocoder is never reached: a POST must not spend a Nominatim request or
// a cache write.
func TestGeocodeRejectsNonGet(t *testing.T) {
	locations := &fakeLocations{keys: []string{"nagoya-japan"}}
	locator := &fakeLocator{coords: groupie.Coordinates{Lat: 35.1815, Lon: 136.9066}}
	handler, err := NewGeocodeHandler(locations, locator, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewGeocodeHandler() error = %v", err)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/geocode?location=nagoya-japan", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if got := response.Header().Get("Allow"); got != http.MethodGet {
		t.Errorf("Allow = %q, want %q", got, http.MethodGet)
	}
	if got, want := response.Body.String(), "Method Not Allowed\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if locator.calls != 0 {
		t.Errorf("locator called %d times, want 0", locator.calls)
	}
}

// G-H2…G-H4: the handler needs exactly one non-empty location; anything else
// is answered with 400 and never reaches the geocoder.
func TestGeocodeRejectsBadLocationParameter(t *testing.T) {
	for _, tt := range []struct {
		name   string
		target string
	}{
		{name: "G-H2 missing location", target: "/api/geocode"},
		{name: "G-H3 empty location", target: "/api/geocode?location="},
		{name: "G-H4 repeated location", target: "/api/geocode?location=nagoya-japan&location=los_angeles-usa"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			locations := &fakeLocations{keys: []string{"nagoya-japan", "los_angeles-usa"}}
			locator := &fakeLocator{coords: groupie.Coordinates{Lat: 35.1815, Lon: 136.9066}}
			handler, err := NewGeocodeHandler(locations, locator, log.New(io.Discard, "", 0))
			if err != nil {
				t.Fatalf("NewGeocodeHandler() error = %v", err)
			}

			response := get(t, handler, tt.target)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if got, want := response.Body.String(), "Bad Request\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			if locator.calls != 0 {
				t.Errorf("locator called %d times, want 0", locator.calls)
			}
		})
	}
}

// G-H5, G-H6: only exact catalogue keys reach the geocoder, so the endpoint
// is not an open proxy to Nominatim. Keys are case-sensitive: NAGOYA-JAPAN
// is not nagoya-japan.
func TestGeocodeRejectsKeysOutsideCatalogue(t *testing.T) {
	for _, tt := range []struct {
		name   string
		target string
	}{
		{name: "G-H5 unknown key", target: "/api/geocode?location=nowhere-zz"},
		{name: "G-H6 key in another case", target: "/api/geocode?location=NAGOYA-JAPAN"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			locations := &fakeLocations{keys: []string{"nagoya-japan", "los_angeles-usa"}}
			locator := &fakeLocator{coords: groupie.Coordinates{Lat: 35.1815, Lon: 136.9066}}
			handler, err := NewGeocodeHandler(locations, locator, log.New(io.Discard, "", 0))
			if err != nil {
				t.Fatalf("NewGeocodeHandler() error = %v", err)
			}

			response := get(t, handler, tt.target)

			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
			}
			if got, want := response.Body.String(), "Not Found\n"; got != want {
				t.Errorf("body = %q, want %q", got, want)
			}
			if locator.calls != 0 {
				t.Errorf("locator called %d times, want 0", locator.calls)
			}
		})
	}
}

// G-H7: the geocoder answered but found no match; the visitor gets 404, the
// same answer as for a key outside the catalogue.
func TestGeocodeAnswersNotFoundWhenGeocoderHasNoMatch(t *testing.T) {
	locations := &fakeLocations{keys: []string{"nagoya-japan"}}
	locator := &fakeLocator{err: groupie.ErrLocationNotFound}
	handler, err := NewGeocodeHandler(locations, locator, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatalf("NewGeocodeHandler() error = %v", err)
	}

	response := get(t, handler, "/api/geocode?location=nagoya-japan")

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if got, want := response.Body.String(), "Not Found\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

// G-H8: any other geocoder failure is the upstream's fault: 502, a fixed body
// that never shows the upstream error, and exactly one log line for us.
func TestGeocodeAnswersBadGatewayOnGeocoderFailure(t *testing.T) {
	locations := &fakeLocations{keys: []string{"nagoya-japan"}}
	locator := &fakeLocator{err: errors.New("nominatim: status 503")}
	var logs bytes.Buffer
	handler, err := NewGeocodeHandler(locations, locator, log.New(&logs, "", 0))
	if err != nil {
		t.Fatalf("NewGeocodeHandler() error = %v", err)
	}

	response := get(t, handler, "/api/geocode?location=nagoya-japan")

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	if got, want := response.Body.String(), "Bad Gateway\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if got := strings.Count(logs.String(), "\n"); got != 1 {
		t.Errorf("log lines = %d, want 1; logs: %q", got, logs.String())
	}
}
