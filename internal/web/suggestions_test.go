package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"groupie-tracker/internal/groupie"
)

type fakeSuggester struct {
	suggestions []groupie.Suggestion
	lastQuery   string
	lastLimit   int
	timesCalled int
}

func (fake *fakeSuggester) Suggestions(query string, limit int) []groupie.Suggestion {
	fake.lastQuery = query
	fake.lastLimit = limit
	fake.timesCalled++
	return fake.suggestions
}

func suggestionsHandler(t *testing.T, catalogue SuggestionFinder) http.Handler {
	t.Helper()
	handler, err := NewSuggestionsHandler(catalogue)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func decodeSuggestions(t *testing.T, body []byte) []suggestionResponse {
	t.Helper()
	var decoded []suggestionResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	return decoded
}

func TestSuggestionsRespondWithJSON(t *testing.T) {
	catalogue := &fakeSuggester{suggestions: []groupie.Suggestion{
		{Label: "Queen", Category: groupie.CategoryArtist},
		{Label: "osaka-japan", Category: groupie.CategoryLocation},
	}}
	response := get(t, suggestionsHandler(t, catalogue), "/api/search/suggestions?q=qu")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("content type = %q", got)
	}

	decoded := decodeSuggestions(t, response.Body.Bytes())
	want := []suggestionResponse{
		{Label: "Queen", Category: groupie.CategoryArtist},
		{Label: "Osaka, Japan", Category: groupie.CategoryLocation},
	}
	for i, suggestion := range want {
		if decoded[i] != suggestion {
			t.Errorf("suggestion %d = %+v, want %+v", i, decoded[i], suggestion)
		}
	}
}

func TestSuggestionsPassQueryAndLimitThrough(t *testing.T) {
	catalogue := &fakeSuggester{}
	get(t, suggestionsHandler(t, catalogue), "/api/search/suggestions?q=japan")

	if catalogue.lastQuery != "japan" {
		t.Errorf("query = %q, want %q", catalogue.lastQuery, "japan")
	}
	if catalogue.lastLimit != suggestionLimit {
		t.Errorf("limit = %d, want %d", catalogue.lastLimit, suggestionLimit)
	}
}

func TestSuggestionsReturnAnEmptyArrayNotNull(t *testing.T) {
	// A short or unmatched query must still produce valid JSON the browser
	// can iterate over without a null check.
	response := get(t, suggestionsHandler(t, &fakeSuggester{}), "/api/search/suggestions?q=a")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if body := response.Body.String(); body != "[]" {
		t.Errorf("body = %q, want %q", body, "[]")
	}
}

func TestSuggestionsWithoutAQueryParameter(t *testing.T) {
	catalogue := &fakeSuggester{}
	response := get(t, suggestionsHandler(t, catalogue), "/api/search/suggestions")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if catalogue.lastQuery != "" {
		t.Errorf("query = %q, want empty", catalogue.lastQuery)
	}
}

func TestSuggestionsAreNotCached(t *testing.T) {
	response := get(t, suggestionsHandler(t, &fakeSuggester{}), "/api/search/suggestions?q=qu")
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "no-store")
	}
}

func TestSuggestionsRejectOtherMethods(t *testing.T) {
	response := httptest.NewRecorder()
	suggestionsHandler(t, &fakeSuggester{}).ServeHTTP(response,
		httptest.NewRequest(http.MethodPost, "/api/search/suggestions?q=qu", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", response.Code)
	}
	if got := response.Header().Get("Allow"); got != "GET" {
		t.Errorf("Allow = %q, want %q", got, "GET")
	}
}
