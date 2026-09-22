package groupie

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func fetchRelations(ctx context.Context, client *http.Client, baseURL string) (relationCollectionJSON, error) {
	var collection relationCollectionJSON
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/relation", nil)

	if err != nil {
		return collection, err
	}
	resp, err := client.Do(req)

	if err != nil {
		return collection, err
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return collection, fmt.Errorf("fetch relations: unexpected HTTP status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return collection, fmt.Errorf("read relation body: %w", err)
	}

	err = json.Unmarshal(data, &collection)
	if err != nil {
		return collection, fmt.Errorf("relation JSON: %w", err)
	}

	return collection, nil
}
