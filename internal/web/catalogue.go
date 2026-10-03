package web

import "groupie-tracker/internal/groupie"

// CatalogueLister is the only catalogue behavior the home handler needs.
type CatalogueLister interface {
	AllArtists() groupie.Result
	FilterOptions() groupie.FilterOptions
}

// ArtistFinder supports the detail handler without exposing API transport data.
type ArtistFinder interface {
	FindArtist(id int) (groupie.Artist, bool)
}

// ArtistSearcher supports validated combined search and filter requests.
type ArtistSearcher interface {
	Search(criteria groupie.Criteria) groupie.Result
	FilterOptions() groupie.FilterOptions
}

// SuggestionFinder supports the JSON suggestion handler.
type SuggestionFinder interface {
	Suggestions(query string, limit int) []groupie.Suggestion
}

// Catalogue is everything the assembled application reads from the snapshot.
type Catalogue interface {
	CatalogueLister
	ArtistFinder
	ArtistSearcher
	SuggestionFinder
}
