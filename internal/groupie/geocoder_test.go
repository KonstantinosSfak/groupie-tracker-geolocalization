package groupie

import (
	"net/http"
	"testing"
	"time"
)

func validGeocoderConfig() GeocoderConfig {
	return GeocoderConfig{
		Client:      &http.Client{},
		BaseURL:     "http://example.test",
		UserAgent:   "Kostis",
		MinInterval: 10 * time.Millisecond,
	}
}

func TestNewGeocoderValidatesConfig(t *testing.T) {
	tests := []struct {
		name    string
		edit    func(c *GeocoderConfig)
		wantErr bool
	}{
		{name: "valid", edit: func(c *GeocoderConfig) {}, wantErr: false},
		{name: "empty user agent", edit: func(c *GeocoderConfig) { c.UserAgent = "" }, wantErr: true},
		{name: "nil client", edit: func(c *GeocoderConfig) { c.Client = nil }, wantErr: true},
		{name: "empty base url", edit: func(c *GeocoderConfig) { c.BaseURL = "" }, wantErr: true},
		{name: "negative interval", edit: func(c *GeocoderConfig) { c.MinInterval = -10 * time.Millisecond }, wantErr: true},
		{name: "zero interval", edit: func(c *GeocoderConfig) { c.MinInterval = 0 }, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validGeocoderConfig()    // fresh valid config for every case
			tt.edit(&cfg)                   // break at most one field
			_, err := NewGeocoder(cfg, nil) // only the validation error matters here

			if (err != nil) != tt.wantErr {
				t.Errorf("NewGeocoder() error = %v, wantErr %v", err, tt.wantErr)
			}

		})
	}
}
