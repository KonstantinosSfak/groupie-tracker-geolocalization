package groupie

import (
	"sort"
	"strconv"
	"strings"
)

// Suggestion categories, in the priority order the PRD fixes. When more
// matches exist than the limit allows, earlier categories are offered first.
const (
	CategoryArtist       = "artist/band"
	CategoryMember       = "member"
	CategoryLocation     = "location"
	CategoryFirstAlbum   = "first album"
	CategoryCreationDate = "creation date"
)

// MinSuggestionLength is the shortest query that produces suggestions. Below
// it the result is empty rather than an error, so a visitor deleting text sees
// the panel close instead of a failure.
const MinSuggestionLength = 2

// Suggestions returns labelled matches for a partial query.
//
// Labels are alphabetical within each category, duplicates are removed by
// category and normalized label, and the combined list is capped at limit.
// Location labels are raw relation keys; the web layer turns them into
// readable text, as it does everywhere else.
func Suggestions(artists []Artist, query string, limit int) []Suggestion {
	normalized := normalize(query)
	if len([]rune(normalized)) < MinSuggestionLength || limit <= 0 {
		return nil
	}

	byCategory := map[string]map[string]bool{}
	add := func(category, label string) {
		if label == "" || !strings.Contains(normalize(label), normalized) {
			return
		}
		if byCategory[category] == nil {
			byCategory[category] = map[string]bool{}
		}
		byCategory[category][label] = true
	}

	for _, artist := range artists {
		add(CategoryArtist, artist.Name)
		for _, member := range artist.Members {
			add(CategoryMember, member)
		}
		for _, concert := range artist.Concerts {
			// Locations match on every form of the key, so typing a bare
			// country still offers the places inside it.
			if locationMatches(concert.LocationKey, normalized) {
				if byCategory[CategoryLocation] == nil {
					byCategory[CategoryLocation] = map[string]bool{}
				}
				byCategory[CategoryLocation][concert.LocationKey] = true
			}
		}
		if !artist.FirstAlbum.IsZero() {
			add(CategoryFirstAlbum, artist.FirstAlbum.Format(albumDateLayout))
		}
		add(CategoryCreationDate, strconv.Itoa(artist.CreationYear))
	}

	order := []string{
		CategoryArtist, CategoryMember, CategoryLocation,
		CategoryFirstAlbum, CategoryCreationDate,
	}
	suggestions := make([]Suggestion, 0, limit)
	for _, category := range order {
		for _, label := range sortedStrings(byCategory[category]) {
			if len(suggestions) == limit {
				return suggestions
			}
			suggestions = append(suggestions, Suggestion{Label: label, Category: category})
		}
	}
	return suggestions
}

func sortedStrings(set map[string]bool) []string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}
