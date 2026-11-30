package groupie

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// LoadGeocache reads the cache file at path (location key -> Coordinates).
// A missing file is normal on the first start and returns an empty map and
// nil. Any other read problem or invalid JSON returns an error; the caller
// decides whether to ignore it and start with an empty cache.
func LoadGeocache(path string) (map[string]Coordinates, error) {
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return map[string]Coordinates{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("geocache: read: %w", err)
	}
	var cache map[string]Coordinates
	err = json.Unmarshal(data, &cache)

	if err != nil {
		return nil, fmt.Errorf("geocache: decode: %w", err)
	}
	return cache, nil
}

// saveGeocache writes found as JSON to a temp file in the same folder as
// path, then renames it over path. The rename replaces the file in one step,
// so a crash never leaves a half-written cache; on any error the temp file is
// removed and the old file stays as it was.
func saveGeocache(path string, found map[string]Coordinates) error {
	data, err1 := json.Marshal(found)

	if err1 != nil {
		return fmt.Errorf("geocache: encode: %w", err1)
	}

	tmp, err2 := os.CreateTemp(filepath.Dir(path), "geocache-*.tmp")

	if err2 != nil {
		return fmt.Errorf("geocache: create temp file: %w", err2)
	}
	defer os.Remove(tmp.Name()) // clean up the temp file however we leave

	_, err3 := tmp.Write(data)

	if err3 != nil {
		tmp.Close()
		return fmt.Errorf("geocache: write temp file: %w", err3)
	}

	err4 := tmp.Close()

	if err4 != nil {
		return fmt.Errorf("geocache: close temp file: %w", err4)
	}

	err5 := os.Rename(tmp.Name(), path)

	if err5 != nil {
		return fmt.Errorf("geocache: rename: %w", err5)
	}
	return nil
}
