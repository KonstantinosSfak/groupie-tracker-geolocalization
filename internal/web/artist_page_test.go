package web

import (
	"reflect"
	"testing"
	"time"

	"groupie-tracker/internal/groupie"
)

func TestPrepareArtistPage(t *testing.T) {
	artist := groupie.Artist{
		ID:           17,
		Name:         "The Signals",
		ImageURL:     "/static/images/artist-placeholder.svg",
		CreationYear: 2001,
		FirstAlbum:   time.Date(2003, time.January, 2, 0, 0, 0, 0, time.UTC),
		Members:      []string{"Alex", "Sam"},
		// The catalogue orders groups by their earliest date, not alphabetically.
		Concerts: []groupie.ConcertGroup{
			{
				LocationKey: "los_angeles-usa",
				Dates: []time.Time{
					time.Date(2019, time.September, 1, 0, 0, 0, 0, time.UTC),
					time.Date(2019, time.October, 3, 0, 0, 0, 0, time.UTC),
				},
			},
			{
				LocationKey: "athens-greece",
				Dates: []time.Time{
					time.Date(2019, time.September, 2, 0, 0, 0, 0, time.UTC),
					time.Date(2019, time.September, 4, 0, 0, 0, 0, time.UTC),
					time.Date(2019, time.October, 8, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	}

	// Copy the slices too, so an accidental change to catalogue data is visible.
	original := artist
	original.Members = append([]string(nil), artist.Members...)
	original.Concerts = append([]groupie.ConcertGroup(nil), artist.Concerts...)
	for i, concert := range artist.Concerts {
		original.Concerts[i].Dates = append([]time.Time(nil), concert.Dates...)
	}

	got := prepareArtistPage(artist)
	want := artistPageData{
		Title: "The Signals",
		Artist: artistDetailCard{
			Name:         "The Signals",
			ImageURL:     "/static/images/artist-placeholder.svg",
			CreationYear: 2001,
			FirstAlbum:   "Jan 2, 2003",
			Members:      []string{"Alex", "Sam"},
			Concerts: []concertPageData{
				{Location: "Los Angeles, USA", Dates: []string{"Sep 1, 2019", "Oct 3, 2019"}},
				{Location: "Athens, Greece", Dates: []string{"Sep 2, 2019", "Sep 4, 2019", "Oct 8, 2019"}},
			},
		},
		ShowCount: 5,
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("prepareArtistPage() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(artist, original) {
		t.Errorf("prepareArtistPage changed catalogue data: got %#v, want %#v", artist, original)
	}
}

func TestPrepareArtistPageWithoutConcerts(t *testing.T) {
	for _, tt := range []struct {
		name     string
		concerts []groupie.ConcertGroup
	}{
		{name: "nil concerts", concerts: nil},
		{name: "empty concerts", concerts: []groupie.ConcertGroup{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			artist := groupie.Artist{
				ID:           17,
				Name:         "The Signals",
				ImageURL:     "/static/images/artist-placeholder.svg",
				CreationYear: 2001,
				FirstAlbum:   time.Date(2003, time.January, 2, 0, 0, 0, 0, time.UTC),
				Members:      []string{"Alex", "Sam"},
				Concerts:     tt.concerts,
			}

			page := prepareArtistPage(artist)

			if len(page.Artist.Concerts) != 0 {
				t.Errorf("concert groups = %d, want 0", len(page.Artist.Concerts))
			}
			if page.ShowCount != 0 {
				t.Errorf("show count = %d, want 0", page.ShowCount)
			}
			if page.Title != "The Signals" || page.Artist.Name != "The Signals" {
				t.Errorf("artist identity lost without concerts: title = %q, name = %q", page.Title, page.Artist.Name)
			}
		})
	}
}
