package groupie

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// These cases exercise the relation-content rules in PRD section 5.2.
func TestFetchRelationsInvalidContent(t *testing.T) {
	invalidDateFixture, err := os.ReadFile("../../testdata/invalid-relation-date.json")
	if err != nil {
		t.Fatalf("read invalid-date relation fixture: %v", err)
	}

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing record ID",
			body: `{"index":[{"datesLocations":{}}]}`,
		},
		{
			name: "duplicate IDs with identical data",
			body: `{"index":[{"id":1,"datesLocations":{}},{"id":1,"datesLocations":{}}]}`,
		},
		{
			name: "duplicate IDs with different data",
			body: `{"index":[{"id":1,"datesLocations":{}},{"id":1,"datesLocations":{"athens-greece":["20-08-2019"]}}]}`,
		},
		{
			name: "empty location",
			body: `{"index":[{"id":1,"datesLocations":{"":["20-08-2019"]}}]}`,
		},
		{
			name: "whitespace-only location",
			body: `{"index":[{"id":1,"datesLocations":{" \t\n":["20-08-2019"]}}]}`,
		},
		{
			name: "empty date list",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":[]}}]}`,
		},
		{
			name: "null date list",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":null}}]}`,
		},
		{
			name: "invalid calendar date fixture",
			body: string(invalidDateFixture),
		},
		{
			name: "leap day in non-leap year",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["29-02-2023"]}}]}`,
		},
		{
			name: "empty date string",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":[""]}}]}`,
		},
		{
			name: "day missing leading zero",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["1-08-2019"]}}]}`,
		},
		{
			name: "month missing leading zero",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["01-8-2019"]}}]}`,
		},
		{
			name: "year-first date",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["2019-08-20"]}}]}`,
		},
		{
			name: "wrong date separator",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["20/08/2019"]}}]}`,
		},
		{
			name: "date has surrounding whitespace",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":[" 20-08-2019 "]}}]}`,
		},
		{
			name: "invalid second date",
			body: `{"index":[{"id":1,"datesLocations":{"athens-greece":["20-08-2019","31-02-2020"]}}]}`,
		},
		{
			name: "invalid later record",
			body: `{"index":[{"id":1,"datesLocations":{}},{"id":2,"datesLocations":{"athens-greece":["31-02-2020"]}}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			_, err := fetchRelations(context.Background(), server.Client(), server.URL)
			if err == nil {
				t.Fatal("fetchRelations accepted invalid relation content; want an error")
			}
		})
	}
}

func TestFetchRelationsValidContent(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantDates []string
	}{
		{
			name:      "single record with ID unrelated to collection position",
			body:      `{"index":[{"id":17,"datesLocations":{"athens-greece":["20-08-2019","21-08-2019"]}}]}`,
			wantDates: []string{"20-08-2019", "21-08-2019"},
		},
		{
			name:      "valid leap day",
			body:      `{"index":[{"id":17,"datesLocations":{"athens-greece":["29-02-2024"]}}]}`,
			wantDates: []string{"29-02-2024"},
		},
		{
			name: "empty concert object",
			body: `{"index":[{"id":17,"datesLocations":{}}]}`,
		},
		{
			name: "null concerts",
			body: `{"index":[{"id":17,"datesLocations":null}]}`,
		},
		{
			name: "absent concerts",
			body: `{"index":[{"id":17}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			collection, err := fetchRelations(context.Background(), server.Client(), server.URL)
			if err != nil {
				t.Fatalf("fetch valid relations: %v", err)
			}
			if len(collection.Index) != 1 {
				t.Fatalf("relation count: got %d, want 1", len(collection.Index))
			}
			relation := collection.Index[0]
			if relation.ID != 17 {
				t.Fatalf("relation ID: got %d, want 17", relation.ID)
			}

			if len(tt.wantDates) == 0 {
				if len(relation.DatesLocations) != 0 {
					t.Fatalf("no-concert location count: got %d, want 0", len(relation.DatesLocations))
				}
				return
			}
			if len(relation.DatesLocations) != 1 {
				t.Fatalf("location count: got %d, want 1", len(relation.DatesLocations))
			}
			dates := relation.DatesLocations["athens-greece"]
			if len(dates) != len(tt.wantDates) {
				t.Fatalf("athens-greece date count: got %d, want %d", len(dates), len(tt.wantDates))
			}
			for i, want := range tt.wantDates {
				if dates[i] != want {
					t.Errorf("athens-greece date %d: got %q, want %q", i, dates[i], want)
				}
			}
		})
	}
}
