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
				// Los Angeles is visited, left for Athens and visited again,
				// so its Stops are 1 and 4: tour order, not card order.
				{
					Location:    "Los Angeles, USA",
					LocationKey: "los_angeles-usa",
					Dates: []concertDate{
						{Text: "Sep 1, 2019", DateTime: "2019-09-01", Stop: 1},
						{Text: "Oct 3, 2019", DateTime: "2019-10-03", Stop: 4},
					},
				},
				{
					Location:    "Athens, Greece",
					LocationKey: "athens-greece",
					Dates: []concertDate{
						{Text: "Sep 2, 2019", DateTime: "2019-09-02", Stop: 2},
						{Text: "Sep 4, 2019", DateTime: "2019-09-04", Stop: 3},
						{Text: "Oct 8, 2019", DateTime: "2019-10-08", Stop: 5},
					},
				},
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

// tourOrder gives every concert date its 1-based position in the whole tour:
// all dates sorted together, ties on the same day broken by location key.
// The result keeps the card layout: one slice per group, one Stop per date.
func TestTourOrder(t *testing.T) {
	day := func(month time.Month, d int) time.Time {
		return time.Date(2019, month, d, 0, 0, 0, 0, time.UTC)
	}
	for _, tt := range []struct {
		name     string
		concerts []groupie.ConcertGroup
		want     [][]int
	}{
		{
			name: "G-P2 groups already in tour order",
			concerts: []groupie.ConcertGroup{
				{LocationKey: "dunedin-new_zealand", Dates: []time.Time{day(time.January, 10)}},
				{LocationKey: "sydney-australia", Dates: []time.Time{day(time.January, 12)}},
				{LocationKey: "tokyo-japan", Dates: []time.Time{day(time.January, 15)}},
				{LocationKey: "new_york-usa", Dates: []time.Time{day(time.January, 20), day(time.January, 21)}},
			},
			want: [][]int{{1}, {2}, {3}, {4, 5}},
		},
		{
			// Numbering the cards in order would give [[1 2] [3]] here.
			name: "return visit interleaves the groups",
			concerts: []groupie.ConcertGroup{
				{LocationKey: "paris-france", Dates: []time.Time{day(time.March, 1), day(time.March, 10)}},
				{LocationKey: "berlin-germany", Dates: []time.Time{day(time.March, 5)}},
			},
			want: [][]int{{1, 3}, {2}},
		},
		{
			name: "G-P3 same date ordered by location key",
			concerts: []groupie.ConcertGroup{
				{LocationKey: "las_vegas-usa", Dates: []time.Time{day(time.May, 5)}},
				{LocationKey: "del_mar-usa", Dates: []time.Time{day(time.May, 5)}},
			},
			want: [][]int{{2}, {1}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tourOrder(tt.concerts); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("tourOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}

// G-P1: Queen-shaped tour (golden_tests.md §Tour-order fixtures). Eight
// cards with one date each, already in tour order, so card n carries Stop n;
// the first card gets its key, machine date and Stop through prepareArtistPage.
func TestPrepareArtistPageQueenTour(t *testing.T) {
	stops := []struct {
		key  string
		date time.Time
	}{
		{"nagoya-japan", time.Date(2019, time.January, 30, 0, 0, 0, 0, time.UTC)},
		{"los_angeles-usa", time.Date(2019, time.August, 20, 0, 0, 0, 0, time.UTC)},
		{"georgia-usa", time.Date(2019, time.August, 22, 0, 0, 0, 0, time.UTC)},
		{"north_carolina-usa", time.Date(2019, time.August, 23, 0, 0, 0, 0, time.UTC)},
		{"saitama-japan", time.Date(2020, time.January, 26, 0, 0, 0, 0, time.UTC)},
		{"osaka-japan", time.Date(2020, time.January, 28, 0, 0, 0, 0, time.UTC)},
		{"penrose-new_zealand", time.Date(2020, time.February, 7, 0, 0, 0, 0, time.UTC)},
		{"dunedin-new_zealand", time.Date(2020, time.February, 10, 0, 0, 0, 0, time.UTC)},
	}
	artist := groupie.Artist{ID: 1, Name: "Queen"}
	for _, s := range stops {
		artist.Concerts = append(artist.Concerts, groupie.ConcertGroup{LocationKey: s.key, Dates: []time.Time{s.date}})
	}

	page := prepareArtistPage(artist)

	cards := page.Artist.Concerts
	if len(cards) != len(stops) {
		t.Fatalf("cards = %d, want %d", len(cards), len(stops))
	}
	if page.ShowCount != 8 {
		t.Errorf("ShowCount = %d, want 8", page.ShowCount)
	}
	if got := cards[0].LocationKey; got != "nagoya-japan" {
		t.Errorf("card 1 LocationKey = %q, want %q", got, "nagoya-japan")
	}
	wantFirst := concertDate{Text: "Jan 30, 2019", DateTime: "2019-01-30", Stop: 1}
	if got := cards[0].Dates[0]; got != wantFirst {
		t.Errorf("card 1 date = %+v, want %+v", got, wantFirst)
	}
	for i, card := range cards {
		if card.LocationKey != stops[i].key {
			t.Errorf("card %d LocationKey = %q, want %q", i+1, card.LocationKey, stops[i].key)
		}
		if got := card.Dates[0].Stop; got != i+1 {
			t.Errorf("card %d (%s) Stop = %d, want %d", i+1, card.LocationKey, got, i+1)
		}
	}
}
