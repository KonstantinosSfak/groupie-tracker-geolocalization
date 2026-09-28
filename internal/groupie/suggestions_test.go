package groupie

import (
	"reflect"
	"testing"
	"time"
)

// suggestionFixture deliberately repeats a member name across two bands and
// shares a location, so deduplication has something to remove.
func suggestionFixture(t *testing.T) []Artist {
	t.Helper()
	return []Artist{
		{
			ID: 1, Name: "Japandroids",
			Members:      []string{"Brian King", "David Prowse"},
			CreationYear: 2006, FirstAlbum: date(t, "04-05-2009"),
			Concerts: []ConcertGroup{
				{LocationKey: "osaka-japan", Dates: []time.Time{date(t, "28-01-2020")}},
				{LocationKey: "saitama-japan", Dates: []time.Time{date(t, "30-01-2020")}},
			},
		},
		{
			ID: 2, Name: "Jane's Addiction",
			Members:      []string{"Dave Navarro", "Brian King"},
			CreationYear: 1985, FirstAlbum: date(t, "15-03-1987"),
			Concerts: []ConcertGroup{
				{LocationKey: "nagoya-japan", Dates: []time.Time{date(t, "02-02-2020")}},
				{LocationKey: "osaka-japan", Dates: []time.Time{date(t, "05-02-2020")}},
			},
		},
	}
}

func TestSuggestionsRequireTwoCharacters(t *testing.T) {
	artists := suggestionFixture(t)
	for _, query := range []string{"", " ", "j", "  j  "} {
		if got := Suggestions(artists, query, 10); got != nil {
			t.Errorf("Suggestions(%q) = %v, want nil", query, got)
		}
	}
	if got := Suggestions(artists, "ja", 10); len(got) == 0 {
		t.Error("two characters should produce suggestions")
	}
}

func TestSuggestionsCategoryPriorityAndAlphabeticalOrder(t *testing.T) {
	got := Suggestions(suggestionFixture(t), "ja", 10)
	want := []Suggestion{
		{Label: "Jane's Addiction", Category: CategoryArtist},
		{Label: "Japandroids", Category: CategoryArtist},
		{Label: "nagoya-japan", Category: CategoryLocation},
		{Label: "osaka-japan", Category: CategoryLocation},
		{Label: "saitama-japan", Category: CategoryLocation},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Suggestions = %v, want %v", got, want)
	}
}

func TestSuggestionsDeduplicateSharedValues(t *testing.T) {
	// "Brian King" plays in both bands; osaka-japan hosts both.
	got := Suggestions(suggestionFixture(t), "brian", 10)
	want := []Suggestion{{Label: "Brian King", Category: CategoryMember}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Suggestions = %v, want %v", got, want)
	}

	locations := Suggestions(suggestionFixture(t), "osaka", 10)
	if len(locations) != 1 {
		t.Errorf("shared location produced %d suggestions, want 1", len(locations))
	}
}

func TestSuggestionsMatchEveryCategory(t *testing.T) {
	artists := suggestionFixture(t)
	for _, tt := range []struct {
		name     string
		query    string
		label    string
		category string
	}{
		{name: "artist", query: "japandr", label: "Japandroids", category: CategoryArtist},
		{name: "member", query: "navarro", label: "Dave Navarro", category: CategoryMember},
		{name: "location by country", query: "japan", label: "nagoya-japan", category: CategoryLocation},
		{name: "first album", query: "15-03-1987", label: "15-03-1987", category: CategoryFirstAlbum},
		{name: "creation date", query: "1985", label: "1985", category: CategoryCreationDate},
	} {
		t.Run(tt.name, func(t *testing.T) {
			found := false
			for _, suggestion := range Suggestions(artists, tt.query, 10) {
				if suggestion.Label == tt.label && suggestion.Category == tt.category {
					found = true
				}
			}
			if !found {
				t.Errorf("query %q did not offer %q as %s", tt.query, tt.label, tt.category)
			}
		})
	}
}

func TestSuggestionsRespectTheLimit(t *testing.T) {
	artists := suggestionFixture(t)
	got := Suggestions(artists, "ja", 2)
	if len(got) != 2 {
		t.Fatalf("limit 2 returned %d suggestions", len(got))
	}
	// The limit takes from the highest-priority category first.
	for _, suggestion := range got {
		if suggestion.Category != CategoryArtist {
			t.Errorf("limited list contains %s, want only %s", suggestion.Category, CategoryArtist)
		}
	}
	if Suggestions(artists, "ja", 0) != nil {
		t.Error("a zero limit should produce no suggestions")
	}
}

func TestSuggestionsAreCaseInsensitive(t *testing.T) {
	upper := Suggestions(suggestionFixture(t), "JAPANDROIDS", 10)
	lower := Suggestions(suggestionFixture(t), "japandroids", 10)
	if !reflect.DeepEqual(upper, lower) {
		t.Errorf("case changed the result: %v vs %v", upper, lower)
	}
}

func TestSuggestionsForUnknownQuery(t *testing.T) {
	if got := Suggestions(suggestionFixture(t), "zzzz", 10); len(got) != 0 {
		t.Errorf("unknown query returned %v", got)
	}
}
