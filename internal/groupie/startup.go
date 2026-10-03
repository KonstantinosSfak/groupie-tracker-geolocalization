package groupie

import (
	"context"
	"net/http"
	"sync"
)

// fetchAll runs the artists and relations fetches concurrently. The first
// failure cancels the other fetch, and fetchAll returns that first error with
// no partial data. It always waits for both goroutines before returning.
func fetchAll(ctx context.Context, client *http.Client, baseURL string) ([]artistJSON, relationCollectionJSON, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg        sync.WaitGroup
		once      sync.Once
		firstErr  error
		artists   []artistJSON
		relations relationCollectionJSON
	)

	// The sibling's later context.Canceled is a consequence; only the root
	// cause is kept.
	fail := func(err error) {
		once.Do(func() {
			firstErr = err
			cancel()
		})
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		result, err := fetchArtists(ctx, client, baseURL)
		if err != nil {
			fail(err)
			return
		}
		artists = result
	}()
	go func() {
		defer wg.Done()
		result, err := fetchRelations(ctx, client, baseURL)
		if err != nil {
			fail(err)
			return
		}
		relations = result
	}()
	wg.Wait()

	if firstErr != nil {
		return nil, relationCollectionJSON{}, firstErr
	}
	return artists, relations, nil
}
