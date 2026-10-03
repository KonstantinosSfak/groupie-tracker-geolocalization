package groupie

import (
	"context"
	"net/http"
	"slices"
)

// Catalogue is the validated, immutable snapshot that request handlers read.
// It is built once at startup; no method makes API calls or lets a caller
// mutate the stored data.
type Catalogue struct {
	artists []Artist
	byID    map[int]int // artist ID -> index in artists
	options FilterOptions
}

// LoadCatalogue fetches, validates, and joins the API data into a Catalogue.
// It returns either a complete catalogue or an error, never partial data.
func LoadCatalogue(ctx context.Context, client *http.Client, baseURL string) (*Catalogue, error) {
	artistsJSON, relations, err := fetchAll(ctx, client, baseURL)
	if err != nil {
		return nil, err
	}
	artists, err := joinArtists(artistsJSON, relations)
	if err != nil {
		return nil, err
	}
	return newCatalogue(artists), nil
}

func newCatalogue(artists []Artist) *Catalogue {
	byID := make(map[int]int, len(artists))
	for i, artist := range artists {
		byID[artist.ID] = i
	}
	return &Catalogue{
		artists: artists,
		byID:    byID,
		options: DeriveFilterOptions(artists),
	}
}

// AllArtists is an unfiltered search. Search builds fresh slices, so the
// result shares no memory with the catalogue.
func (c *Catalogue) AllArtists() Result {
	return Search(c.artists, Criteria{})
}

func (c *Catalogue) Search(criteria Criteria) Result {
	return Search(c.artists, criteria)
}

func (c *Catalogue) Suggestions(query string, limit int) []Suggestion {
	return Suggestions(c.artists, query, limit)
}

func (c *Catalogue) FilterOptions() FilterOptions {
	return FilterOptions{
		YearBounds:   c.options.YearBounds,
		MemberCounts: slices.Clone(c.options.MemberCounts),
		Locations:    slices.Clone(c.options.Locations),
	}
}

// FindArtist returns a deep copy: Artist holds slices, and copying the struct
// alone would still share their backing arrays with the catalogue.
func (c *Catalogue) FindArtist(id int) (Artist, bool) {
	i, ok := c.byID[id]
	if !ok {
		return Artist{}, false
	}
	artist := c.artists[i]
	artist.Members = slices.Clone(artist.Members)
	concerts := make([]ConcertGroup, len(artist.Concerts))
	for j, group := range artist.Concerts {
		concerts[j] = ConcertGroup{LocationKey: group.LocationKey, Dates: slices.Clone(group.Dates)}
	}
	artist.Concerts = concerts
	return artist, true
}
