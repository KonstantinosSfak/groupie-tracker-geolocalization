package groupie

import "time"

// ArtistSummary contains the data needed by a catalogue card.
type ArtistSummary struct {
	ID           int
	Name         string
	ImageURL     string
	CreationYear int
	MemberCount  int
}

// ConcertGroup contains the validated concerts at one raw API location key.
// Dates and groups are ordered chronologically by the catalogue.
type ConcertGroup struct {
	LocationKey string
	Dates       []time.Time
}

// Artist is the validated detail representation, independent of API JSON and HTML.
type Artist struct {
	ID           int
	Name         string
	ImageURL     string
	Members      []string
	CreationYear int
	FirstAlbum   time.Time
	Concerts     []ConcertGroup
}

// Statistics describes the artists in one catalogue result.
type Statistics struct {
	Shows     int
	Locations int
	Countries int
}

// Result keeps summaries and their matching statistics together.
type Result struct {
	Artists    []ArtistSummary
	Statistics Statistics
}

// Criteria is validated browser search and filter input.
type Criteria struct {
	Query        string
	CreationMin  *int
	CreationMax  *int
	AlbumMin     *int
	AlbumMax     *int
	MemberCounts []int
	LocationKeys []string
}

// FilterOptions contains raw catalogue values for the web layer to label.
type FilterOptions struct {
	YearBounds   YearBounds
	MemberCounts []int
	Locations    []string
}

// YearBounds are the minimum and maximum years available in the full catalogue.
type YearBounds struct {
	CreationMin int
	CreationMax int
	AlbumMin    int
	AlbumMax    int
}

// Suggestion is a search suggestion before JSON presentation.
type Suggestion struct {
	Label    string
	Category string
}
