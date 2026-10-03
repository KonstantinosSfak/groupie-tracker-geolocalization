package groupie

import (
	"testing"
	"time"
)

func relationsFor(ids ...int) relationCollectionJSON {
	var collection relationCollectionJSON
	for _, id := range ids {
		collection.Index = append(collection.Index, relationJSON{
			ID:             id,
			DatesLocations: map[string][]string{"london-uk": {"01-01-2020"}},
		})
	}
	return collection
}

func TestJoinArtistsByIDNotPosition(t *testing.T) {
	artists := []artistJSON{
		{ID: 1, Name: "Queen", FirstAlbum: "14-12-1973"},
		{ID: 2, Name: "SOJA", FirstAlbum: "05-06-2002"},
	}
	// Relations arrive in the opposite order to the artists.
	relations := relationCollectionJSON{Index: []relationJSON{
		{ID: 2, DatesLocations: map[string][]string{"paris-france": {"02-02-2021"}}},
		{ID: 1, DatesLocations: map[string][]string{"london-uk": {"01-01-2020"}}},
	}}

	got, err := joinArtists(artists, relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got[0].Name != "Queen" || got[0].Concerts[0].LocationKey != "london-uk" {
		t.Errorf("Queen got concerts %+v, want london-uk", got[0].Concerts)
	}
	if got[1].Name != "SOJA" || got[1].Concerts[0].LocationKey != "paris-france" {
		t.Errorf("SOJA got concerts %+v, want paris-france", got[1].Concerts)
	}
	if want := time.Date(1973, 12, 14, 0, 0, 0, 0, time.UTC); !got[0].FirstAlbum.Equal(want) {
		t.Errorf("first album = %v, want %v", got[0].FirstAlbum, want)
	}
}

func TestJoinArtistsSortsConcerts(t *testing.T) {
	artists := []artistJSON{{ID: 1, Name: "Queen", FirstAlbum: "14-12-1973"}}
	relations := relationCollectionJSON{Index: []relationJSON{{ID: 1, DatesLocations: map[string][]string{
		"paris-france": {"05-05-2021", "01-05-2021"},
		"london-uk":    {"01-01-2020"},
	}}}}

	got, err := joinArtists(artists, relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	concerts := got[0].Concerts
	if concerts[0].LocationKey != "london-uk" || concerts[1].LocationKey != "paris-france" {
		t.Fatalf("groups not ordered by earliest date: %+v", concerts)
	}
	if !concerts[1].Dates[0].Before(concerts[1].Dates[1]) {
		t.Errorf("dates not sorted: %v", concerts[1].Dates)
	}
}

func TestJoinArtistsRejects(t *testing.T) {
	tests := []struct {
		name      string
		artists   []artistJSON
		relations relationCollectionJSON
	}{
		{"artist without relation", []artistJSON{{ID: 1, FirstAlbum: "01-01-2000"}, {ID: 2, FirstAlbum: "01-01-2000"}}, relationsFor(1)},
		{"orphan relation", []artistJSON{{ID: 1, FirstAlbum: "01-01-2000"}}, relationsFor(1, 2)},
		{"bad first album", []artistJSON{{ID: 1, FirstAlbum: "2000-01-01"}}, relationsFor(1)},
		{"bad concert date", []artistJSON{{ID: 1, FirstAlbum: "01-01-2000"}}, relationCollectionJSON{Index: []relationJSON{
			{ID: 1, DatesLocations: map[string][]string{"london-uk": {"*01-01-2020"}}},
		}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := joinArtists(tt.artists, tt.relations)
			if err == nil {
				t.Fatal("expected an error")
			}
			if got != nil {
				t.Errorf("got partial result %+v with an error", got)
			}
		})
	}
}
