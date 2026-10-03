package groupie

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	validArtistsBody   = `[{"id":1,"name":"Queen"}]`
	validRelationsBody = `{"index":[{"id":1,"datesLocations":{"london-uk":["01-01-2020"]}}]}`
)

func TestFetchAllSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/artists":
			io.WriteString(w, validArtistsBody)
		case "/relation":
			io.WriteString(w, validRelationsBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	artists, relations, err := fetchAll(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(artists) != 1 || len(relations.Index) != 1 {
		t.Fatalf("got %d artists and %d relations, want 1 and 1", len(artists), len(relations.Index))
	}
}

// Relations fails fast while artists hangs until its request is canceled.
// fetchAll must cancel artists, wait for it, and report the relations error.
func TestFetchAllCancelsSiblingAndReportsRootCause(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/artists":
			<-r.Context().Done()
		case "/relation":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	artists, relations, err := fetchAll(ctx, server.Client(), server.URL)
	if err == nil {
		t.Fatal("expected an error")
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got sibling's cancellation %v, want the relations failure", err)
	}
	if !strings.Contains(err.Error(), "503") {
		t.Fatalf("got %v, want the 503 from relations", err)
	}
	if artists != nil || relations.Index != nil {
		t.Fatal("got partial data with an error")
	}
}
