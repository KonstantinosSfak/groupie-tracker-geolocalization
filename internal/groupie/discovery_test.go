package groupie

import (
	"reflect"
	"testing"
	"time"
)

func date(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("02-01-2006", value)
	if err != nil {
		t.Fatalf("parse %q: %v", value, err)
	}
	return parsed
}

func TestLocationForms(t *testing.T) {
	for _, tt := range []struct {
		name string
		key  string
		want []string
	}{
		{
			name: "single word place",
			key:  "london-uk",
			want: []string{"london-uk", "london", "uk", "london, uk"},
		},
		{
			name: "underscored place",
			key:  "los_angeles-usa",
			want: []string{"los_angeles-usa", "los angeles", "usa", "los angeles, usa"},
		},
		{
			name: "underscored country",
			key:  "willemstad-netherlands_antilles",
			want: []string{
				"willemstad-netherlands_antilles", "willemstad",
				"netherlands antilles", "willemstad, netherlands antilles",
			},
		},
		{
			name: "key without a country",
			key:  "atlantis",
			want: []string{"atlantis"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := locationForms(tt.key); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("locationForms(%q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}

func TestLocationMatches(t *testing.T) {
	for _, tt := range []struct {
		name  string
		key   string
		query string
		want  bool
	}{
		{name: "raw key", key: "london-uk", query: "london-uk", want: true},
		{name: "bare country", key: "saitama-japan", query: "japan", want: true},
		{name: "readable label", key: "texas-usa", query: "texas, usa", want: true},
		{name: "place only", key: "sao_paulo-brazil", query: "sao paulo", want: true},
		{name: "partial place", key: "new_york-usa", query: "new yo", want: true},
		{name: "underscored input", key: "new_york-usa", query: "new_york", want: true},
		{name: "unrelated", key: "london-uk", query: "tokyo", want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := locationMatches(tt.key, normalize(tt.query)); got != tt.want {
				t.Errorf("locationMatches(%q, %q) = %t, want %t", tt.key, tt.query, got, tt.want)
			}
		})
	}
}

func TestNormalizeTrimsAndLowercases(t *testing.T) {
	if got := normalize("  Queen  "); got != "queen" {
		t.Errorf("normalize = %q, want %q", got, "queen")
	}
}

func filterOptionsFixture(t *testing.T) []Artist {
	t.Helper()
	return []Artist{
		{
			ID: 1, Name: "Aurora Atlas",
			Members:      []string{"Mira Vale", "Theo North", "June Reed"},
			CreationYear: 1970, FirstAlbum: date(t, "14-12-1973"),
			Concerts: []ConcertGroup{
				{LocationKey: "los_angeles-usa", Dates: []time.Time{date(t, "20-08-2019")}},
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

func TestDeriveFilterOptions(t *testing.T) {
	options := DeriveFilterOptions(filterOptionsFixture(t))

	wantBounds := YearBounds{CreationMin: 1970, CreationMax: 2008, AlbumMin: 1973, AlbumMax: 2010}
	if options.YearBounds != wantBounds {
		t.Errorf("YearBounds = %+v, want %+v", options.YearBounds, wantBounds)
	}
	if want := []int{1, 3, 4}; !reflect.DeepEqual(options.MemberCounts, want) {
		t.Errorf("MemberCounts = %v, want %v", options.MemberCounts, want)
	}
	// Ordered by country, then by place: france, japan, usa.
	if want := []string{"paris-france", "osaka-japan", "los_angeles-usa"}; !reflect.DeepEqual(options.Locations, want) {
		t.Errorf("Locations = %v, want %v", options.Locations, want)
	}
}

func TestDeriveFilterOptionsWithNoArtists(t *testing.T) {
	options := DeriveFilterOptions(nil)
	if options.YearBounds != (YearBounds{}) || options.MemberCounts != nil || options.Locations != nil {
		t.Errorf("empty catalogue produced %+v, want a zero value", options)
	}
}

func TestDeriveFilterOptionsDeduplicatesLocations(t *testing.T) {
	options := DeriveFilterOptions(filterOptionsFixture(t))
	seen := map[string]bool{}
	for _, key := range options.Locations {
		if seen[key] {
			t.Fatalf("location %q appears more than once", key)
		}
		seen[key] = true
	}
}
