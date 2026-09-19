package groupie

// These private types describe the observed API JSON. Endpoint operations in
// Phase 1 will decode into them, then validate and transform before publishing
// application values.
type artistJSON struct {
	ID              int      `json:"id"`
	Image           string   `json:"image"`
	Name            string   `json:"name"`
	Members         []string `json:"members"`
	CreationDate    int      `json:"creationDate"`
	FirstAlbum      string   `json:"firstAlbum"`
	LocationsURL    string   `json:"locations"`
	ConcertDatesURL string   `json:"concertDates"`
	RelationsURL    string   `json:"relations"`
}

type relationCollectionJSON struct {
	Index []relationJSON `json:"index"`
}

type relationJSON struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
