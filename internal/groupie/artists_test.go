package groupie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateArtists(t *testing.T) {
	tests := []struct {
		name    string
		artists []artistJSON
		wantErr bool
	}{
		{name: "valid", artists: []artistJSON{{ID: 1, Name: "Queen"}, {ID: 2, Name: "SOJA"}}, wantErr: false},
		{name: "empty", artists: []artistJSON{}, wantErr: true},
		{name: "nil", artists: nil, wantErr: true},
		{name: "zero id", artists: []artistJSON{{ID: 0, Name: "Queen"}}, wantErr: true},
		{name: "negative id", artists: []artistJSON{{ID: -1, Name: "Queen"}}, wantErr: true},
		{name: "empty name", artists: []artistJSON{{ID: 1, Name: ""}}, wantErr: true},
		{name: "duplicate id", artists: []artistJSON{{ID: 1, Name: "Queen"}, {ID: 1, Name: "SOJA"}}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateArtists(tt.artists)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateArtists() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFetchArtists(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "success", status: http.StatusOK, body: `[{"id":1,"name":"Queen"},{"id":2,"name":"SOJA"}]`, wantErr: false},
		{name: "server error", status: http.StatusServiceUnavailable, body: `[{"id":1,"name":"Queen"}]`, wantErr: true},
		{name: "not found", status: http.StatusNotFound, body: ``, wantErr: true},
		{name: "html instead of json", status: http.StatusOK, body: `<html>oops</html>`, wantErr: true},
		{name: "object instead of array", status: http.StatusOK, body: `{"id":1,"name":"Queen"}`, wantErr: true},
		{name: "empty array", status: http.StatusOK, body: `[]`, wantErr: true},
		{name: "null", status: http.StatusOK, body: `null`, wantErr: true},
		{name: "duplicate id", status: http.StatusOK, body: `[{"id":1,"name":"Queen"},{"id":1,"name":"SOJA"}]`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/artists" {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()

			artists, err := fetchArtists(context.Background(), server.Client(), server.URL)
			if (err != nil) != tt.wantErr {
				t.Fatalf("fetchArtists() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if artists != nil {
					t.Errorf("got %d artists with an error, want nil", len(artists))
				}
				return
			}
			if len(artists) != 2 || artists[0].ID != 1 || artists[1].Name != "SOJA" {
				t.Errorf("got %+v, want Queen (1) and SOJA (2)", artists)
			}
		})
	}
}

func TestFetchArtistsCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"id":1,"name":"Queen"}]`)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fetchArtists(ctx, server.Client(), server.URL)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
