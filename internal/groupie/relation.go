package groupie

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func fetchRelations(ctx context.Context, client *http.Client, baseURL string) (relationCollectionJSON, error) {
	var collection relationCollectionJSON
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/relation", nil)

	if err != nil {
		return collection, fmt.Errorf("fetch relations: unable to create request: %w", err)
	}
	resp, err := client.Do(req)

	if err != nil {
		return collection, fmt.Errorf("fetch relations: could not execute the request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return collection, fmt.Errorf("fetch relations: unexpected HTTP status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return collection, fmt.Errorf("fetch relations: unable to read body: %w", err)
	}

	err = json.Unmarshal(data, &collection)
	if err != nil {
		return collection, fmt.Errorf("fetch relations: unable to unmarshal JSON: %w", err)
	}

	if collection.Index == nil {
		return collection, fmt.Errorf("fetch relations: response requires an index array")
	}

	seen := make(map[int]bool)

	for _, relation := range collection.Index {

		if relation.ID <= 0 {
			return collection, fmt.Errorf("fetch relations: invalid ID %d", relation.ID)
		}

		if seen[relation.ID] {
			return collection, fmt.Errorf("fetch relations: duplicate ID %d", relation.ID)
		}

		seen[relation.ID] = true

		for location, dates := range relation.DatesLocations {
			newLocation := strings.TrimSpace(location)

			if newLocation == "" {
				return collection, fmt.Errorf("fetch relations: relation id %d: empty or whitespace location", relation.ID)
			}

			if len(dates) < 1 {
				return collection, fmt.Errorf("fetch relations: relation id %d: location %q has no dates", relation.ID, location)
			}

			for _, date := range dates {
				parsedDate, err := time.Parse("02-01-2006", date)

				if err != nil {
					return collection, fmt.Errorf("fetch relations: relation id %d: invalid date %q", relation.ID, date)
				}

				formattedDate := parsedDate.Format("02-01-2006")

				if date != formattedDate {
					return collection, fmt.Errorf("fetch relations: relation id %d: invalid date %q", relation.ID, date)
				}
			}
		}
	}

	return collection, nil
}
