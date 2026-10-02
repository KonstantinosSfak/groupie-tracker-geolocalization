package groupie

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func fetchArtists(ctx context.Context, client *http.Client, baseURL string) ([]artistJSON, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/artists", nil)
	if err != nil {
		return nil, fmt.Errorf("fetch artists: unable to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch artists: could not execute the request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch artists: unexpected HTTP status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch artists: unable to read body: %w", err)
	}

	var artists []artistJSON
	err = json.Unmarshal(data, &artists)
	if err != nil {
		return nil, fmt.Errorf("fetch artists: unable to unmarshal JSON: %w", err)
	}
	return artists, nil
}
