package groupie

import (
	"sort"
	"strings"
)

// normalize prepares any value for case-insensitive comparison. Search input
// and catalogue values pass through the same function so that matching cannot
// drift between the two sides.
func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// splitLocationKey separates a raw relation key such as "los_angeles-usa" into
// its place and country halves. Every key in the inspected dataset contained
// exactly one hyphen; a key without one is treated as a place with no country
// rather than being discarded, so an unexpected shape degrades quietly instead
// of losing an artist from search results.
func splitLocationKey(key string) (place, country string) {
	parts := strings.SplitN(key, "-", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return parts[0], ""
}

// spaced turns the API's underscore word separator into ordinary spaces, so
// "los_angeles" can be matched by someone typing "los angeles".
func spaced(value string) string {
	return strings.ReplaceAll(value, "_", " ")
}

// locationForms returns every normalized string a location key should match.
//
// The audit scripts search for three different shapes of the same place: the
// raw relation key ("london-uk"), a bare country ("Japan"), and a readable
// label ("Texas, USA"). Rather than guessing which one a visitor will type,
// each key contributes all of them.
func locationForms(key string) []string {
	place, country := splitLocationKey(key)
	forms := []string{normalize(key), normalize(spaced(place))}
	if country != "" {
		forms = append(forms, normalize(spaced(country)))
		forms = append(forms, normalize(spaced(place))+", "+normalize(spaced(country)))
	}
	return dedupe(forms)
}

// locationMatches reports whether a normalized query appears in any form of
// the key.
func locationMatches(key, normalizedQuery string) bool {
	for _, form := range locationForms(key) {
		if strings.Contains(form, normalizedQuery) {
			return true
		}
	}
	return false
}

// DeriveFilterOptions collects the filter choices offered by the whole
// catalogue. It is computed once from the published snapshot, never per
// request, and it describes the full catalogue rather than the current result.
func DeriveFilterOptions(artists []Artist) FilterOptions {
	if len(artists) == 0 {
		return FilterOptions{}
	}

	bounds := YearBounds{
		CreationMin: artists[0].CreationYear,
		CreationMax: artists[0].CreationYear,
		AlbumMin:    artists[0].FirstAlbum.Year(),
		AlbumMax:    artists[0].FirstAlbum.Year(),
	}
	memberCounts := map[int]bool{}
	locations := map[string]bool{}

	for _, artist := range artists {
		if artist.CreationYear < bounds.CreationMin {
			bounds.CreationMin = artist.CreationYear
		}
		if artist.CreationYear > bounds.CreationMax {
			bounds.CreationMax = artist.CreationYear
		}
		albumYear := artist.FirstAlbum.Year()
		if albumYear < bounds.AlbumMin {
			bounds.AlbumMin = albumYear
		}
		if albumYear > bounds.AlbumMax {
			bounds.AlbumMax = albumYear
		}
		memberCounts[len(artist.Members)] = true
		for _, concert := range artist.Concerts {
			locations[concert.LocationKey] = true
		}
	}

	return FilterOptions{
		YearBounds:   bounds,
		MemberCounts: sortedInts(memberCounts),
		Locations:    sortedLocationKeys(locations),
	}
}

// sortedLocationKeys orders location keys by country and then by place.
//
// With 189 keys across 47 countries, ordering by country groups the 126 United
// States entries into one block instead of scattering them through the list.
func sortedLocationKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		placeI, countryI := splitLocationKey(keys[i])
		placeJ, countryJ := splitLocationKey(keys[j])
		if countryI != countryJ {
			return countryI < countryJ
		}
		return placeI < placeJ
	})
	return keys
}

func sortedInts(set map[int]bool) []int {
	values := make([]int, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	sort.Ints(values)
	return values
}

func dedupe(values []string) []string {
	seen := make(map[string]bool, len(values))
	unique := values[:0]
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}
