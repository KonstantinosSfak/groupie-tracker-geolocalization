package groupie

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testCatalogue() *Catalogue {
	date := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	return newCatalogue([]Artist{
		{ID: 1, Name: "Queen", Members: []string{"Freddie"}, CreationYear: 1970, FirstAlbum: date,
			Concerts: []ConcertGroup{{LocationKey: "london-uk", Dates: []time.Time{date}}}},
		{ID: 2, Name: "SOJA", Members: []string{"Jacob", "Bob"}, CreationYear: 1997, FirstAlbum: date},
	})
}

func TestCatalogueFindArtist(t *testing.T) {
	c := testCatalogue()
	if _, ok := c.FindArtist(99); ok {
		t.Fatal("found an artist that does not exist")
	}
	artist, ok := c.FindArtist(1)
	if !ok || artist.Name != "Queen" {
		t.Fatalf("got %+v, %v; want Queen", artist, ok)
	}
}

func TestCatalogueFindArtistReturnsCopy(t *testing.T) {
	c := testCatalogue()
	artist, _ := c.FindArtist(1)
	artist.Members[0] = "changed"
	artist.Concerts[0].LocationKey = "changed"
	artist.Concerts[0].Dates[0] = time.Time{}

	again, _ := c.FindArtist(1)
	if again.Members[0] != "Freddie" || again.Concerts[0].LocationKey != "london-uk" || again.Concerts[0].Dates[0].IsZero() {
		t.Fatalf("caller mutation leaked into the catalogue: %+v", again)
	}
}

func TestCatalogueFilterOptionsReturnsCopy(t *testing.T) {
	c := testCatalogue()
	options := c.FilterOptions()
	options.Locations[0] = "changed"
	options.MemberCounts[0] = 99

	again := c.FilterOptions()
	if again.Locations[0] == "changed" || again.MemberCounts[0] == 99 {
		t.Fatalf("caller mutation leaked into the catalogue: %+v", again)
	}
}

func TestCatalogueAllArtists(t *testing.T) {
	if got := len(testCatalogue().AllArtists().Artists); got != 2 {
		t.Fatalf("got %d artists, want 2", got)
	}
}

func TestLoadCatalogue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/artists":
			io.WriteString(w, `[{"id":1,"name":"Queen","members":["Freddie"],"creationDate":1970,"firstAlbum":"14-12-1973"}]`)
		case "/relation":
			io.WriteString(w, validRelationsBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c, err := LoadCatalogue(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	artist, ok := c.FindArtist(1)
	if !ok || artist.Name != "Queen" || len(artist.Concerts) != 1 {
		t.Fatalf("got %+v, %v; want Queen with one concert group", artist, ok)
	}
}
