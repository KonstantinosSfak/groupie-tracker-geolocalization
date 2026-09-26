package groupie

import (
	"reflect"
	"testing"
	"time"
)

// searchFixture mirrors the shapes the real catalogue contains: a multi-member
// band, a solo artist, a band with no concerts, and two bands sharing one
// location.
func searchFixture(t *testing.T) []Artist {
	t.Helper()
	return []Artist{
		{
			ID: 1, Name: "Aurora Atlas",
			Members:      []string{"Mira Vale", "Theo North", "June Reed"},
			CreationYear: 1970, FirstAlbum: date(t, "14-12-1973"),
			Concerts: []ConcertGroup{
				{LocationKey: "los_angeles-usa", Dates: []time.Time{
					date(t, "20-08-2019"), date(t, "21-08-2019"),
				}},
				{LocationKey: "osaka-japan", Dates: []time.Time{date(t, "28-01-2020")}},
			},
		},
		{
			ID: 2, Name: "Neon Harbor",
			Members:      []string{"Ari Sol"},
			CreationYear: 1994, FirstAlbum: date(t, "25-03-1996"),
			Concerts: []ConcertGroup{
				{LocationKey: "los_angeles-usa", Dates: []time.Time{date(t, "05-04-2022")}},
				{LocationKey: "paris-france", Dates: []time.Time{date(t, "01-06-2023")}},
			},
		},
		{
			ID: 3, Name: "Quiet Current",
			Members:      []string{"Lena Moss", "Omar Finch", "Eva Shore", "Samir West"},
			CreationYear: 2008, FirstAlbum: date(t, "02-06-2010"),
		},
	}
}

func names(result Result) []string {
	found := make([]string, 0, len(result.Artists))
	for _, artist := range result.Artists {
		found = append(found, artist.Name)
	}
	return found
}

func intPtr(value int) *int { return &value }

func TestSearchQueryCategories(t *testing.T) {
	artists := searchFixture(t)
	for _, tt := range []struct {
		name  string
		query string
		want  []string
	}{
		{name: "artist name", query: "Aurora", want: []string{"Aurora Atlas"}},
		{name: "artist name is case-insensitive", query: "aurora atlas", want: []string{"Aurora Atlas"}},
		{name: "member name", query: "Ari Sol", want: []string{"Neon Harbor"}},
		{name: "member partial", query: "moss", want: []string{"Quiet Current"}},
		{name: "location raw key", query: "osaka-japan", want: []string{"Aurora Atlas"}},
		{name: "location country only", query: "japan", want: []string{"Aurora Atlas"}},
		{name: "location shared by two", query: "los angeles", want: []string{"Aurora Atlas", "Neon Harbor"}},
		{name: "first album date", query: "14-12-1973", want: []string{"Aurora Atlas"}},
		{name: "creation year", query: "1994", want: []string{"Neon Harbor"}},
		{name: "untrimmed input", query: "  Neon  ", want: []string{"Neon Harbor"}},
		{name: "no match", query: "zzzz", want: []string{}},
		{
			name:  "empty query returns everything",
			query: "",
			want:  []string{"Aurora Atlas", "Neon Harbor", "Quiet Current"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := names(Search(artists, Criteria{Query: tt.query}))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("query %q matched %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestSearchFilters(t *testing.T) {
	artists := searchFixture(t)
	for _, tt := range []struct {
		name     string
		criteria Criteria
		want     []string
	}{
		{
			name:     "creation range is inclusive at both ends",
			criteria: Criteria{CreationMin: intPtr(1970), CreationMax: intPtr(1994)},
			want:     []string{"Aurora Atlas", "Neon Harbor"},
		},
		{
			name:     "creation minimum only",
			criteria: Criteria{CreationMin: intPtr(1994)},
			want:     []string{"Neon Harbor", "Quiet Current"},
		},
		{
			name:     "album range is inclusive at both ends",
			criteria: Criteria{AlbumMin: intPtr(1973), AlbumMax: intPtr(1996)},
			want:     []string{"Aurora Atlas", "Neon Harbor"},
		},
		{
			name:     "single member count",
			criteria: Criteria{MemberCounts: []int{1}},
			want:     []string{"Neon Harbor"},
		},
		{
			name:     "member counts combine with OR",
			criteria: Criteria{MemberCounts: []int{1, 4}},
			want:     []string{"Neon Harbor", "Quiet Current"},
		},
		{
			name:     "single location",
			criteria: Criteria{LocationKeys: []string{"paris-france"}},
			want:     []string{"Neon Harbor"},
		},
		{
			name:     "locations combine with OR",
			criteria: Criteria{LocationKeys: []string{"osaka-japan", "paris-france"}},
			want:     []string{"Aurora Atlas", "Neon Harbor"},
		},
		{
			name:     "an artist with no concerts fails any location filter",
			criteria: Criteria{LocationKeys: []string{"los_angeles-usa"}},
			want:     []string{"Aurora Atlas", "Neon Harbor"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := names(Search(artists, tt.criteria))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("criteria %+v matched %v, want %v", tt.criteria, got, tt.want)
			}
		})
	}
}

func TestSearchCombinesCategoriesWithAnd(t *testing.T) {
	artists := searchFixture(t)
	for _, tt := range []struct {
		name     string
		criteria Criteria
		want     []string
	}{
		{
			name: "query and member count",
			criteria: Criteria{
				Query:        "los angeles",
				MemberCounts: []int{1},
			},
			want: []string{"Neon Harbor"},
		},
		{
			name: "creation range and member count",
			criteria: Criteria{
				CreationMin: intPtr(1970), CreationMax: intPtr(2008),
				MemberCounts: []int{1},
			},
			want: []string{"Neon Harbor"},
		},
		{
			name: "location and creation range exclude each other",
			criteria: Criteria{
				LocationKeys: []string{"osaka-japan"},
				CreationMin:  intPtr(1990),
			},
			want: []string{},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := names(Search(artists, tt.criteria))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("criteria %+v matched %v, want %v", tt.criteria, got, tt.want)
			}
		})
	}
}

func TestSearchReturnsEachArtistOnce(t *testing.T) {
	// "a" appears in the name, a member, and a location of the first artist.
	result := Search(searchFixture(t), Criteria{Query: "a"})
	seen := map[int]bool{}
	for _, artist := range result.Artists {
		if seen[artist.ID] {
			t.Fatalf("artist %d appears more than once", artist.ID)
		}
		seen[artist.ID] = true
	}
}

func TestSearchPreservesCatalogueOrder(t *testing.T) {
	result := Search(searchFixture(t), Criteria{})
	want := []string{"Aurora Atlas", "Neon Harbor", "Quiet Current"}
	if got := names(result); !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestSearchSummaryFields(t *testing.T) {
	result := Search(searchFixture(t), Criteria{Query: "Aurora"})
	if len(result.Artists) != 1 {
		t.Fatalf("expected one artist, got %d", len(result.Artists))
	}
	want := ArtistSummary{ID: 1, Name: "Aurora Atlas", CreationYear: 1970, MemberCount: 3}
	if result.Artists[0] != want {
		t.Errorf("summary = %+v, want %+v", result.Artists[0], want)
	}
}

func TestStatisticsDescribeTheResultNotTheCatalogue(t *testing.T) {
	artists := searchFixture(t)

	whole := Search(artists, Criteria{}).Statistics
	// Five dates across three locations in three countries.
	if want := (Statistics{Shows: 5, Locations: 3, Countries: 3}); whole != want {
		t.Errorf("whole catalogue statistics = %+v, want %+v", whole, want)
	}

	narrowed := Search(artists, Criteria{Query: "Neon"}).Statistics
	if want := (Statistics{Shows: 2, Locations: 2, Countries: 2}); narrowed != want {
		t.Errorf("narrowed statistics = %+v, want %+v", narrowed, want)
	}

	empty := Search(artists, Criteria{Query: "zzzz"}).Statistics
	if want := (Statistics{}); empty != want {
		t.Errorf("empty statistics = %+v, want %+v", empty, want)
	}
}

func TestStatisticsCountSharedLocationsOnce(t *testing.T) {
	// Both artists play los_angeles-usa; it must count as one location.
	result := Search(searchFixture(t), Criteria{LocationKeys: []string{"los_angeles-usa"}})
	if result.Statistics.Locations != 3 {
		t.Errorf("distinct locations = %d, want 3", result.Statistics.Locations)
	}
}
