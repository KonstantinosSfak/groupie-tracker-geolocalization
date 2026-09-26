package groupie

import (
	"strconv"
	"strings"
)

// albumDateLayout is the day-month-year layout the API uses for first-album
// and concert dates. Search compares against this form because that is what a
// visitor copying a date from the site will type.
const albumDateLayout = "02-01-2006"

// Search applies validated criteria to the catalogue and returns the matching
// artists together with statistics describing that result.
//
// Categories combine with AND: a query and a member-count filter must both be
// satisfied. Selections inside one category combine with OR: two member counts
// mean either count is acceptable. Empty criteria return the whole catalogue.
//
// The input order is preserved so that the catalogue decides presentation
// order once, rather than each caller re-sorting.
func Search(artists []Artist, criteria Criteria) Result {
	query := normalize(criteria.Query)
	memberCounts := intSet(criteria.MemberCounts)
	locationKeys := stringSet(criteria.LocationKeys)

	matched := make([]Artist, 0, len(artists))
	for _, artist := range artists {
		if !artist.withinYears(criteria) {
			continue
		}
		if len(memberCounts) > 0 && !memberCounts[len(artist.Members)] {
			continue
		}
		if len(locationKeys) > 0 && !artist.playedAnyOf(locationKeys) {
			continue
		}
		if query != "" && !artist.matchesQuery(query) {
			continue
		}
		matched = append(matched, artist)
	}

	return Result{
		Artists:    summarise(matched),
		Statistics: describe(matched),
	}
}

// withinYears applies both inclusive year ranges. A nil bound means the
// visitor left that end of the slider alone, so it constrains nothing.
func (artist Artist) withinYears(criteria Criteria) bool {
	if criteria.CreationMin != nil && artist.CreationYear < *criteria.CreationMin {
		return false
	}
	if criteria.CreationMax != nil && artist.CreationYear > *criteria.CreationMax {
		return false
	}
	albumYear := artist.FirstAlbum.Year()
	if criteria.AlbumMin != nil && albumYear < *criteria.AlbumMin {
		return false
	}
	if criteria.AlbumMax != nil && albumYear > *criteria.AlbumMax {
		return false
	}
	return true
}

// playedAnyOf reports whether the artist played at least one of the selected
// locations. Selections within the location category are an OR.
func (artist Artist) playedAnyOf(keys map[string]bool) bool {
	for _, concert := range artist.Concerts {
		if keys[concert.LocationKey] {
			return true
		}
	}
	return false
}

// matchesQuery searches the five categories the subject requires: artist name,
// member name, concert location, first-album date, and creation year. A match
// in any one of them is enough.
func (artist Artist) matchesQuery(query string) bool {
	if strings.Contains(normalize(artist.Name), query) {
		return true
	}
	for _, member := range artist.Members {
		if strings.Contains(normalize(member), query) {
			return true
		}
	}
	for _, concert := range artist.Concerts {
		if locationMatches(concert.LocationKey, query) {
			return true
		}
	}
	if !artist.FirstAlbum.IsZero() &&
		strings.Contains(artist.FirstAlbum.Format(albumDateLayout), query) {
		return true
	}
	return strings.Contains(strconv.Itoa(artist.CreationYear), query)
}

// summarise reduces matched artists to the fields a catalogue card needs.
func summarise(artists []Artist) []ArtistSummary {
	summaries := make([]ArtistSummary, 0, len(artists))
	for _, artist := range artists {
		summaries = append(summaries, ArtistSummary{
			ID:           artist.ID,
			Name:         artist.Name,
			ImageURL:     artist.ImageURL,
			CreationYear: artist.CreationYear,
			MemberCount:  len(artist.Members),
		})
	}
	return summaries
}

// describe counts shows, distinct locations, and distinct countries for one
// result. The hero statistics describe what the visitor is currently looking
// at, so they are recomputed per result rather than taken from the catalogue.
func describe(artists []Artist) Statistics {
	locations := map[string]bool{}
	countries := map[string]bool{}
	shows := 0

	for _, artist := range artists {
		for _, concert := range artist.Concerts {
			shows += len(concert.Dates)
			locations[concert.LocationKey] = true
			if _, country := splitLocationKey(concert.LocationKey); country != "" {
				countries[country] = true
			}
		}
	}

	return Statistics{
		Shows:     shows,
		Locations: len(locations),
		Countries: len(countries),
	}
}

func intSet(values []int) map[int]bool {
	if len(values) == 0 {
		return nil
	}
	set := make(map[int]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func stringSet(values []string) map[string]bool {
	if len(values) == 0 {
		return nil
	}
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}
