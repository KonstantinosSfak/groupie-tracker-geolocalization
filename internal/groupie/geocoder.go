package groupie

import (
	"errors"
	"net/http"
	"time"
)

// GeocoderConfig holds the settings a Geocoder needs. NewGeocoder rejects a
// nil Client, an empty BaseURL or UserAgent, and a negative MinInterval.
type GeocoderConfig struct {
	Client *http.Client
	// BaseURL is the geocoding service root (Nominatim in production);
	// tests point it at a local fake server so they never call the real one.
	BaseURL string
	// UserAgent is sent with every request; Nominatim's usage policy
	// requires an identifying value.
	UserAgent string
	// MinInterval is the minimum gap between two outbound requests, shared
	// by warm-up, visitors and retries. Zero means no wait.
	MinInterval time.Duration
	CachePath   string // geocache.json; "" = don't save
}

// Coordinates is a point on the map in decimal degrees. The JSON names are
// the ones stored in geocache.json.
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// ErrLocationNotFound means the geocoding service answered but had no match.
// It is not returned when the service itself fails, so callers can tell a
// missing place (404) from an upstream problem (502) with errors.Is.
var ErrLocationNotFound = errors.New("location not found")

// Geocoder turns catalogue location keys into Coordinates. Create it with
// NewGeocoder; the zero value is not usable.
type Geocoder struct {
	cfg   GeocoderConfig
	found map[string]Coordinates // own copy; never shared with the caller
}

// NewGeocoder validates cfg and returns a Geocoder preloaded with cached.
// cached is copied, so the caller's map is never changed and a nil map is
// fine. An invalid cfg returns an error instead of a Geocoder that would fail
// later on its first request.
func NewGeocoder(cfg GeocoderConfig, cached map[string]Coordinates) (*Geocoder, error) {
	if cfg.Client == nil {
		return nil, errors.New("geocoder: nil client")
	}
	if cfg.BaseURL == "" {
		return nil, errors.New("geocoder: empty BaseURL")
	}
	if cfg.UserAgent == "" {
		return nil, errors.New("geocoder: empty user agent")
	}
	if cfg.MinInterval < 0 {
		return nil, errors.New("geocoder: negative interval")
	}

	found := make(map[string]Coordinates)

	for key, value := range cached {
		found[key] = value
	}

	return &Geocoder{cfg: cfg, found: found}, nil
}
