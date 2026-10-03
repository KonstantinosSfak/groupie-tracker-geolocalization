package web

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"groupie-tracker/internal/groupie"
)

// maxQueryLength is the longest accepted search text, in Unicode characters.
const maxQueryLength = 100

// suggestionLimit caps a suggestion response.
const suggestionLimit = 10

// knownParameters lists every query parameter /search accepts. Anything else
// is rejected rather than ignored, so a typo in a bookmarked URL is reported
// instead of silently returning unfiltered results.
var knownParameters = map[string]bool{
	"q": true, "creationMin": true, "creationMax": true,
	"albumMin": true, "albumMax": true, "members": true, "location": true,
}

// singleValueParameters may appear at most once. The repeatable ones are
// members and location.
var singleValueParameters = []string{"q", "creationMin", "creationMax", "albumMin", "albumMax"}

// NewSearchHandler serves GET /search. Result generation belongs to the
// catalogue; this handler validates browser input, prepares page data, and
// renders into a buffer before committing a status.
func NewSearchHandler(templates *Templates, catalogue ArtistSearcher) (http.Handler, error) {
	if templates == nil || catalogue == nil {
		return nil, fmt.Errorf("search handler requires templates and catalogue")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			renderMethodNotAllowed(w, templates)
			return
		}
		options := catalogue.FilterOptions()
		criteria, err := parseCriteria(r.URL.Query(), options)
		if err != nil {
			// The reason stays out of the response: the visitor is told the
			// input was rejected, not which parameter failed validation.
			renderClientError(w, templates, clientErrorPageData{
				Title:   "Search could not be understood",
				Status:  http.StatusBadRequest,
				Heading: "Search could not be understood",
				Message: "Some search or filter values were not valid. Start again from the artist list.",
			})
			return
		}
		data := prepareSearchPage(catalogue.Search(criteria), options, criteria)
		if err := renderPage(w, templates.home, "base", data); err != nil {
			renderInternalError(w, templates.internalError)
		}
	}), nil
}

// parseCriteria validates raw browser input and converts it into catalogue
// criteria. Every failure is reported the same way to the visitor; the
// distinction between them stays in this function for testing.
func parseCriteria(values url.Values, options groupie.FilterOptions) (groupie.Criteria, error) {
	var criteria groupie.Criteria

	for name := range values {
		if !knownParameters[name] {
			return criteria, fmt.Errorf("unknown parameter %q", name)
		}
	}
	for _, name := range singleValueParameters {
		if len(values[name]) > 1 {
			return criteria, fmt.Errorf("parameter %q was repeated", name)
		}
	}

	criteria.Query = strings.TrimSpace(values.Get("q"))
	if len([]rune(criteria.Query)) > maxQueryLength {
		return criteria, fmt.Errorf("query longer than %d characters", maxQueryLength)
	}

	var err error
	if criteria.CreationMin, err = optionalYear(values, "creationMin"); err != nil {
		return criteria, err
	}
	if criteria.CreationMax, err = optionalYear(values, "creationMax"); err != nil {
		return criteria, err
	}
	if criteria.AlbumMin, err = optionalYear(values, "albumMin"); err != nil {
		return criteria, err
	}
	if criteria.AlbumMax, err = optionalYear(values, "albumMax"); err != nil {
		return criteria, err
	}
	if criteria.CreationMin != nil && criteria.CreationMax != nil &&
		*criteria.CreationMin > *criteria.CreationMax {
		return criteria, fmt.Errorf("creation range is inverted")
	}
	if criteria.AlbumMin != nil && criteria.AlbumMax != nil &&
		*criteria.AlbumMin > *criteria.AlbumMax {
		return criteria, fmt.Errorf("album range is inverted")
	}

	if criteria.MemberCounts, err = selectedMembers(values["members"], options.MemberCounts); err != nil {
		return criteria, err
	}
	if criteria.LocationKeys, err = selectedLocations(values["location"], options.Locations); err != nil {
		return criteria, err
	}
	return criteria, nil
}

// optionalYear reads one year bound. An absent or empty value leaves the bound
// unset, which is how an untouched slider handle arrives.
func optionalYear(values url.Values, name string) (*int, error) {
	raw := strings.TrimSpace(values.Get(name))
	if raw == "" {
		return nil, nil
	}
	year, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("parameter %q is not a whole number", name)
	}
	return &year, nil
}

// selectedMembers accepts only member counts the catalogue actually offers.
// Repeated identical values are folded into one selection.
func selectedMembers(raw []string, available []int) ([]int, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	allowed := make(map[int]bool, len(available))
	for _, count := range available {
		allowed[count] = true
	}
	seen := map[int]bool{}
	selected := make([]int, 0, len(raw))
	for _, value := range raw {
		count, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("member count %q is not a whole number", value)
		}
		if !allowed[count] {
			return nil, fmt.Errorf("member count %d is not offered", count)
		}
		if seen[count] {
			continue
		}
		seen[count] = true
		selected = append(selected, count)
	}
	return selected, nil
}

// selectedLocations accepts only raw relation keys the catalogue offers.
func selectedLocations(raw []string, available []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	allowed := make(map[string]bool, len(available))
	for _, key := range available {
		allowed[key] = true
	}
	seen := map[string]bool{}
	selected := make([]string, 0, len(raw))
	for _, key := range raw {
		if !allowed[key] {
			return nil, fmt.Errorf("location %q is not offered", key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		selected = append(selected, key)
	}
	return selected, nil
}

// prepareSearchPage builds home page data for a result that came from
// criteria. It reuses the catalogue preparation and then restores everything
// the visitor chose, so a reloaded or shared URL shows the same page.
func prepareSearchPage(result groupie.Result, options groupie.FilterOptions, criteria groupie.Criteria) homePageData {
	data := prepareHomePage(result, options)
	data.Title = "Search"
	data.Query = criteria.Query
	data.Filters = yearFilterValues{
		CreationMin: yearValue(criteria.CreationMin),
		CreationMax: yearValue(criteria.CreationMax),
		AlbumMin:    yearValue(criteria.AlbumMin),
		AlbumMax:    yearValue(criteria.AlbumMax),
	}

	selectedMemberCounts := map[int]bool{}
	for _, count := range criteria.MemberCounts {
		selectedMemberCounts[count] = true
	}
	for i, option := range data.MemberOptions {
		count, err := strconv.Atoi(option.Value)
		data.MemberOptions[i].Selected = err == nil && selectedMemberCounts[count]
	}

	selectedLocationKeys := map[string]bool{}
	for _, key := range criteria.LocationKeys {
		selectedLocationKeys[key] = true
	}
	for i, option := range data.LocationOptions {
		data.LocationOptions[i].Selected = selectedLocationKeys[option.Value]
	}

	data.ActiveFilters = activeFilters(criteria)
	data.HasActiveCriteria = criteria.Query != "" || len(data.ActiveFilters) > 0
	return data
}

// activeFilter is one applied filter chip. RemoveURL is the current search
// with only this filter taken out, so each chip can be dropped with a plain
// link and no JavaScript.
type activeFilter struct {
	Label     string
	RemoveURL string
}

// activeFilters describes the applied filters in plain language, so the
// visitor can see what is narrowing the results without opening the dialog.
func activeFilters(criteria groupie.Criteria) []activeFilter {
	filters := []activeFilter{}
	if label := rangeLabel("Formed", criteria.CreationMin, criteria.CreationMax); label != "" {
		without := criteria
		without.CreationMin, without.CreationMax = nil, nil
		filters = append(filters, activeFilter{Label: label, RemoveURL: searchURL(without)})
	}
	if label := rangeLabel("First album", criteria.AlbumMin, criteria.AlbumMax); label != "" {
		without := criteria
		without.AlbumMin, without.AlbumMax = nil, nil
		filters = append(filters, activeFilter{Label: label, RemoveURL: searchURL(without)})
	}
	for _, count := range criteria.MemberCounts {
		label := fmt.Sprintf("%d members", count)
		if count == 1 {
			label = "1 member"
		}
		without := criteria
		without.MemberCounts = slices.DeleteFunc(slices.Clone(criteria.MemberCounts), func(c int) bool { return c == count })
		filters = append(filters, activeFilter{Label: label, RemoveURL: searchURL(without)})
	}
	for _, key := range criteria.LocationKeys {
		without := criteria
		without.LocationKeys = slices.DeleteFunc(slices.Clone(criteria.LocationKeys), func(k string) bool { return k == key })
		filters = append(filters, activeFilter{Label: locationLabel(key), RemoveURL: searchURL(without)})
	}
	return filters
}

// searchURL encodes criteria with the same parameter names the form submits.
// Empty criteria lead back to the unfiltered home page.
func searchURL(criteria groupie.Criteria) string {
	values := url.Values{}
	if criteria.Query != "" {
		values.Set("q", criteria.Query)
	}
	for name, year := range map[string]*int{
		"creationMin": criteria.CreationMin, "creationMax": criteria.CreationMax,
		"albumMin": criteria.AlbumMin, "albumMax": criteria.AlbumMax,
	} {
		if year != nil {
			values.Set(name, strconv.Itoa(*year))
		}
	}
	for _, count := range criteria.MemberCounts {
		values.Add("members", strconv.Itoa(count))
	}
	for _, key := range criteria.LocationKeys {
		values.Add("location", key)
	}
	if len(values) == 0 {
		return "/"
	}
	// Encode sorts by key, so the URL does not depend on map order.
	return "/search?" + values.Encode()
}

func rangeLabel(prefix string, min, max *int) string {
	switch {
	case min != nil && max != nil:
		return fmt.Sprintf("%s %d–%d", prefix, *min, *max)
	case min != nil:
		return fmt.Sprintf("%s from %d", prefix, *min)
	case max != nil:
		return fmt.Sprintf("%s until %d", prefix, *max)
	default:
		return ""
	}
}

func yearValue(year *int) string {
	if year == nil {
		return ""
	}
	return strconv.Itoa(*year)
}
