package groupie

import (
	"fmt"
	"slices"
	"time"
)

// joinArtists pairs every artist with its relation by ID, never by position.
// A missing relation, an orphan relation, or an unparsable date rejects the
// whole result, so the catalogue is either complete or not built at all.
func joinArtists(artists []artistJSON, relations relationCollectionJSON) ([]Artist, error) {
	byID := make(map[int]relationJSON, len(relations.Index))
	for _, relation := range relations.Index {
		byID[relation.ID] = relation
	}

	joined := make([]Artist, 0, len(artists))
	for _, a := range artists {
		relation, ok := byID[a.ID]
		if !ok {
			return nil, fmt.Errorf("join: artist id %d has no relation", a.ID)
		}
		// Removing matched relations leaves only orphans in the map.
		delete(byID, a.ID)

		firstAlbum, err := time.Parse(albumDateLayout, a.FirstAlbum)
		if err != nil {
			return nil, fmt.Errorf("join: artist id %d: first album: %w", a.ID, err)
		}

		concerts, err := buildConcerts(relation.DatesLocations)
		if err != nil {
			return nil, fmt.Errorf("join: artist id %d: %w", a.ID, err)
		}

		joined = append(joined, Artist{
			ID:           a.ID,
			Name:         a.Name,
			ImageURL:     a.Image,
			Members:      a.Members,
			CreationYear: a.CreationDate,
			FirstAlbum:   firstAlbum,
			Concerts:     concerts,
		})
	}

	for id := range byID {
		return nil, fmt.Errorf("join: relation id %d has no artist", id)
	}
	return joined, nil
}

// buildConcerts parses each location's dates, sorts them, and orders the
// groups by their earliest date (location key breaks ties, so output is
// deterministic despite random map iteration order).
func buildConcerts(datesLocations map[string][]string) ([]ConcertGroup, error) {
	groups := make([]ConcertGroup, 0, len(datesLocations))
	for location, rawDates := range datesLocations {
		dates := make([]time.Time, 0, len(rawDates))
		for _, raw := range rawDates {
			date, err := time.Parse(albumDateLayout, raw)
			if err != nil {
				return nil, fmt.Errorf("concert at %q: %w", location, err)
			}
			dates = append(dates, date)
		}
		if len(dates) == 0 {
			return nil, fmt.Errorf("concert at %q: no dates", location)
		}
		slices.SortFunc(dates, func(x, y time.Time) int { return x.Compare(y) })
		groups = append(groups, ConcertGroup{LocationKey: location, Dates: dates})
	}

	slices.SortFunc(groups, func(x, y ConcertGroup) int {
		if c := x.Dates[0].Compare(y.Dates[0]); c != 0 {
			return c
		}
		if x.LocationKey < y.LocationKey {
			return -1
		}
		if x.LocationKey > y.LocationKey {
			return 1
		}
		return 0
	})
	return groups, nil
}
