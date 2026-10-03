package web

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"groupie-tracker/internal/groupie"
)

// fakeSearcher records the criteria it received so tests can assert on
// parsing without depending on the real catalogue.
type fakeSearcher struct {
	options  groupie.FilterOptions
	result   groupie.Result
	received groupie.Criteria
	calls    int
}

func (fake *fakeSearcher) Search(criteria groupie.Criteria) groupie.Result {
	fake.received = criteria
	fake.calls++
	return fake.result
}

func (fake *fakeSearcher) FilterOptions() groupie.FilterOptions {
	return fake.options
}

func newFakeSearcher() *fakeSearcher {
	return &fakeSearcher{
		options: groupie.FilterOptions{
			YearBounds:   groupie.YearBounds{CreationMin: 1960, CreationMax: 2020, AlbumMin: 1965, AlbumMax: 2022},
			MemberCounts: []int{1, 3, 4},
			Locations:    []string{"los_angeles-usa", "osaka-japan", "london-uk"},
		},
		result: groupie.Result{
			Artists: []groupie.ArtistSummary{
				{ID: 7, Name: "Aurora Atlas", CreationYear: 1970, MemberCount: 3},
			},
			Statistics: groupie.Statistics{Shows: 3, Locations: 2, Countries: 2},
		},
	}
}

func searchHandler(t *testing.T, catalogue ArtistSearcher) http.Handler {
	t.Helper()
	templates, err := LoadTemplates(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewSearchHandler(templates, catalogue)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func get(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
	return response
}

func TestSearchRejectsInvalidInput(t *testing.T) {
	for _, tt := range []struct {
		name   string
		target string
	}{
		{name: "unknown parameter", target: "/search?sort=name"},
		{name: "repeated single-value parameter", target: "/search?q=a&q=b"},
		{name: "repeated year bound", target: "/search?creationMin=1970&creationMin=1980"},
		{name: "non-numeric year", target: "/search?creationMin=nineteen"},
		{name: "inverted creation range", target: "/search?creationMin=2000&creationMax=1990"},
		{name: "inverted album range", target: "/search?albumMin=2000&albumMax=1990"},
		{name: "unknown member count", target: "/search?members=9"},
		{name: "non-numeric member count", target: "/search?members=three"},
		{name: "unknown location", target: "/search?location=atlantis-nowhere"},
		{name: "query over the length limit", target: "/search?q=" + strings.Repeat("a", 101)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			catalogue := newFakeSearcher()
			response := get(t, searchHandler(t, catalogue), tt.target)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", response.Code)
			}
			if catalogue.calls != 0 {
				t.Error("invalid input reached the catalogue")
			}
			if strings.Contains(response.Body.String(), "parameter") {
				t.Error("response leaked the internal rejection reason")
			}
		})
	}
}

func TestSearchAcceptsValidCriteria(t *testing.T) {
	catalogue := newFakeSearcher()
	response := get(t, searchHandler(t, catalogue),
		"/search?q=queen&creationMin=1970&albumMax=2000&members=1&members=3&location=osaka-japan")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	got := catalogue.received
	if got.Query != "queen" {
		t.Errorf("query = %q, want %q", got.Query, "queen")
	}
	if got.CreationMin == nil || *got.CreationMin != 1970 {
		t.Errorf("creation minimum = %v, want 1970", got.CreationMin)
	}
	if got.CreationMax != nil {
		t.Errorf("creation maximum = %v, want unset", *got.CreationMax)
	}
	if got.AlbumMax == nil || *got.AlbumMax != 2000 {
		t.Errorf("album maximum = %v, want 2000", got.AlbumMax)
	}
	if len(got.MemberCounts) != 2 {
		t.Errorf("member counts = %v, want two values", got.MemberCounts)
	}
	if len(got.LocationKeys) != 1 || got.LocationKeys[0] != "osaka-japan" {
		t.Errorf("locations = %v, want [osaka-japan]", got.LocationKeys)
	}
}

func TestSearchTrimsQueryAndFoldsRepeatedSelections(t *testing.T) {
	catalogue := newFakeSearcher()
	get(t, searchHandler(t, catalogue), "/search?q=++queen++&members=3&members=3")

	if catalogue.received.Query != "queen" {
		t.Errorf("query = %q, want %q", catalogue.received.Query, "queen")
	}
	if len(catalogue.received.MemberCounts) != 1 {
		t.Errorf("member counts = %v, want one value", catalogue.received.MemberCounts)
	}
}

func TestSearchWithNoParametersIsValid(t *testing.T) {
	catalogue := newFakeSearcher()
	response := get(t, searchHandler(t, catalogue), "/search")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if catalogue.calls != 1 {
		t.Fatalf("catalogue called %d times, want 1", catalogue.calls)
	}
	if !reflect.DeepEqual(catalogue.received, groupie.Criteria{}) {
		t.Errorf("criteria = %+v, want a zero value", catalogue.received)
	}
}

func TestSearchPreservesStateInTheRenderedPage(t *testing.T) {
	response := get(t, searchHandler(t, newFakeSearcher()),
		"/search?q=queen&creationMin=1970&members=3&location=osaka-japan")
	body := response.Body.String()

	// The query stays in the field, an active bound keeps its parameter name
	// and value, the selected options are present with readable labels, and
	// the active-filter feedback describes what is applied.
	for _, want := range []string{
		`value="queen"`,
		` name="creationMin"`,
		`value="1970"`,
		`value="3"`,
		`value="osaka-japan"`,
		"Osaka, Japan",
		"Formed from 1970",
		"3 members",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered page does not contain %q", want)
		}
	}
	if strings.Contains(body, ` name="albumMin"`) {
		t.Error("an untouched bound must not be submitted")
	}
}

func TestSearchEscapesQueryInThePage(t *testing.T) {
	response := get(t, searchHandler(t, newFakeSearcher()), "/search?q=%3Cscript%3E")
	body := response.Body.String()
	if strings.Contains(body, "<script>") {
		t.Fatal("query was not escaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Error("escaped query is missing from the field")
	}
}

func TestSearchRejectsOtherMethods(t *testing.T) {
	response := httptest.NewRecorder()
	searchHandler(t, newFakeSearcher()).ServeHTTP(response,
		httptest.NewRequest(http.MethodPost, "/search", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", response.Code)
	}
	if got := response.Header().Get("Allow"); got != "GET" {
		t.Errorf("Allow = %q, want %q", got, "GET")
	}
}

func TestActiveFiltersRemoveOnlyTheirOwnFilter(t *testing.T) {
	year := 1970
	criteria := groupie.Criteria{
		Query:        "queen",
		CreationMin:  &year,
		MemberCounts: []int{4, 5},
		LocationKeys: []string{"london-uk"},
	}

	got := map[string]string{}
	for _, filter := range activeFilters(criteria) {
		got[filter.Label] = filter.RemoveURL
	}
	want := map[string]string{
		"Formed from 1970": "/search?location=london-uk&members=4&members=5&q=queen",
		"4 members":        "/search?creationMin=1970&location=london-uk&members=5&q=queen",
		"5 members":        "/search?creationMin=1970&location=london-uk&members=4&q=queen",
		"London, UK":       "/search?creationMin=1970&members=4&members=5&q=queen",
	}
	for label, url := range want {
		if got[label] != url {
			t.Errorf("%q remove URL = %q, want %q", label, got[label], url)
		}
	}
	if len(criteria.MemberCounts) != 2 {
		t.Error("building a remove URL changed the original criteria")
	}
}

func TestSearchURLWithoutCriteriaIsHome(t *testing.T) {
	if got := searchURL(groupie.Criteria{}); got != "/" {
		t.Fatalf("searchURL(empty) = %q, want /", got)
	}
}
