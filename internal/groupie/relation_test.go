package groupie

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDecodeRelationFixture(t *testing.T) {
	var collection relationCollectionJSON
	data, err := os.ReadFile("../../testdata/relation.json")
	if err != nil {
		t.Fatalf("read relation fixture: %v", err)
	}

	err = json.Unmarshal(data, &collection)

	if err != nil {
		t.Fatalf("unsucceded decoding %v", err)
	}

	if len(collection.Index) != 3 {
		t.Fatalf("got %d, want 3", len(collection.Index))
	}

	if collection.Index[0].ID != 1 {
		t.Fatalf("got %d, want 1", collection.Index[0].ID)
	}
	dates := collection.Index[0].DatesLocations["los_angeles-usa"]

	if len(dates) != 2 {
		t.Fatalf("got %d, want 2", len(dates))
	}

	if dates[0] != "20-08-2019" {
		t.Fatalf("got %q, want 20-08-2019", dates[0])
	}

	if dates[1] != "21-08-2019" {
		t.Fatalf("got %q, want 21-08-2019", dates[1])
	}

	if collection.Index[2].ID != 3 {
		t.Fatalf("got %d, want 3", collection.Index[2].ID)
	}

	if len(collection.Index[2].DatesLocations) != 0 {
		t.Fatalf("got %d, want 0", len(collection.Index[2].DatesLocations))
	}
}

func TestFetchRelations(t *testing.T) {
	data, err := os.ReadFile("../../testdata/relation.json")

	if err != nil {
		t.Fatalf("unsucceded reading of the file %v", err)
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/relation" {
			t.Errorf("request = %s %s, want GET /api/relation", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(data); err != nil {
			t.Errorf("write relation fixture: %v", err)
		}
	}

	server := httptest.NewServer(http.HandlerFunc(handler))

	defer server.Close()

	collection, err := fetchRelations(context.Background(), server.Client(), server.URL+"/api")

	if err != nil {
		t.Fatalf("unfetched relation %v", err)
	}

	if len(collection.Index) != 3 {
		t.Fatalf("got %d, want 3", len(collection.Index))
	}
	want := relationCollectionJSON{
		Index: []relationJSON{
			{
				ID: 1,
				DatesLocations: map[string][]string{
					"los_angeles-usa": {"20-08-2019", "21-08-2019"},
					"osaka-japan":     {"28-01-2020"},
				},
			},
			{
				ID: 2,
				DatesLocations: map[string][]string{
					"los_angeles-usa": {"05-04-2022"},
					"paris-france":    {"01-06-2023"},
				},
			},
			{ID: 3, DatesLocations: map[string][]string{}},
		},
	}
	if !reflect.DeepEqual(collection, want) {
		t.Fatalf("decoded relations = %#v, want %#v", collection, want)
	}
}

func TestFetchRelationsHTTPStatus(t *testing.T) {
	data, err := os.ReadFile("../../testdata/relation.json")
	if err != nil {
		t.Fatalf("read relation fixture: %v", err)
	}

	for _, status := range []int{
		http.StatusFound,
		http.StatusNotFound,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
	} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				// A valid body isolates status rejection from JSON/content errors.
				w.WriteHeader(status)
				if _, err := w.Write(data); err != nil {
					t.Errorf("write relation fixture: %v", err)
				}
			}))
			defer server.Close()

			_, err := fetchRelations(context.Background(), server.Client(), server.URL)
			if err == nil {
				t.Fatalf("expected an error for HTTP %d", status)
			}
			if !strings.Contains(err.Error(), strconv.Itoa(status)) {
				t.Errorf("error %q does not identify HTTP status %d", err, status)
			}
			if strings.Contains(err.Error(), string(data)) {
				t.Error("status error includes the upstream response body")
			}
		})
	}
}

func TestFetchRelationsInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty_body", body: ""},
		{name: "whitespace_only", body: " \n\t"},
		{name: "malformed", body: `{"index":invalid}`},
		{name: "truncated", body: `{"index":[`},
		{name: "trailing_document", body: `{"index":[{"id":1,"datesLocations":{}}]} {}`},
		{name: "trailing_garbage", body: `{"index":[{"id":1,"datesLocations":{}}]} garbage`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(tt.body)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}))
			defer server.Close()

			_, err := fetchRelations(context.Background(), server.Client(), server.URL)
			if err == nil {
				t.Fatal("expected an error for invalid JSON")
			}
			if !strings.Contains(strings.ToLower(err.Error()), "json") {
				t.Errorf("error %q does not identify the JSON failure", err)
			}
		})
	}
}

func TestFetchRelationsInvalidShape(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "top_level_null", body: `null`},
		{name: "missing_index", body: `{}`},
		{name: "index_null", body: `{"index":null}`},
		{name: "top_level_array", body: `[{"id":1,"datesLocations":{}}]`},
		{name: "top_level_string", body: `"relations"`},
		{name: "index_object", body: `{"index":{}}`},
		{name: "index_string", body: `{"index":"relations"}`},
		{name: "record_string", body: `{"index":["relation"]}`},
		{name: "id_string", body: `{"index":[{"id":"one","datesLocations":{}}]}`},
		{name: "locations_array", body: `{"index":[{"id":1,"datesLocations":[]}]}`},
		{name: "date_list_string", body: `{"index":[{"id":1,"datesLocations":{"paris-france":"01-06-2023"}}]}`},
		{name: "date_number", body: `{"index":[{"id":1,"datesLocations":{"paris-france":[123]}}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(tt.body)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}))
			defer server.Close()

			if _, err := fetchRelations(context.Background(), server.Client(), server.URL); err == nil {
				t.Fatal("expected an error for an invalid relation JSON shape")
			}
		})
	}
}
