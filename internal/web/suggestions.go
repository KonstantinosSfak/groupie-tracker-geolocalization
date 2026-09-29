package web

import (
	"encoding/json"
	"fmt"
	"net/http"

	"groupie-tracker/internal/groupie"
)

// suggestionResponse is the JSON shape the browser receives. It carries only
// what the suggestion list displays: nothing about artists, identifiers, or
// the catalogue is exposed here.
type suggestionResponse struct {
	Label    string `json:"label"`
	Category string `json:"category"`
}

// NewSuggestionsHandler serves GET /api/search/suggestions.
//
// A query shorter than the minimum is answered with an empty list and 200
// rather than an error: a visitor deleting characters should see the panel
// close, not a failure.
func NewSuggestionsHandler(catalogue SuggestionFinder) (http.Handler, error) {
	if catalogue == nil {
		return nil, fmt.Errorf("suggestions handler requires a catalogue")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		query := r.URL.Query().Get("q")
		suggestions := catalogue.Suggestions(query, suggestionLimit)

		payload := make([]suggestionResponse, 0, len(suggestions))
		for _, suggestion := range suggestions {
			payload = append(payload, suggestionResponse{
				Label:    suggestionLabel(suggestion),
				Category: suggestion.Category,
			})
		}

		// Encoding into memory first keeps a late marshalling failure from
		// tearing a half-written body, as the HTML pages do.
		body, err := json.Marshal(payload)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
	}), nil
}

// suggestionLabel turns a catalogue value into display text. Locations arrive
// as raw relation keys because the catalogue stores them that way; the web
// layer is where they become readable.
func suggestionLabel(suggestion groupie.Suggestion) string {
	if suggestion.Category == groupie.CategoryLocation {
		return locationLabel(suggestion.Label)
	}
	return suggestion.Label
}
