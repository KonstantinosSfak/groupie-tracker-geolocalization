package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"groupie-tracker/internal/groupie"
	"groupie-tracker/internal/web"
)

const (
	apiBaseURL          = "https://groupietrackers.01edu.ai/api"
	clientTimeout       = 10 * time.Second // per API request
	startupTimeout      = 15 * time.Second // whole catalogue load
	shutdownTimeout     = 10 * time.Second // in-flight requests on Ctrl-C
	geocoderBaseURL     = "https://nominatim.openstreetmap.org"
	geocoderTimeout     = 5 * time.Second // per Nominatim request, well inside WriteTimeout
	geocoderMinInterval = 1 * time.Second // Nominatim policy: at most 1 request/s
	// Nominatim policy: an identifying User-Agent, no stock library value.
	geocoderUserAgent = "groupie-tracker-geolocalization/1.0 (Zone01 student project)"
	geocoderCacheFile = "geocache.json" // generated, git-ignored (D14)
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run returns startup errors to main, which may terminate; once the server is
// listening, request errors are handled by the handlers and never stop it.
func run() error {
	logger := log.New(os.Stderr, "", log.LstdFlags)

	templates, err := web.LoadTemplates("web/templates")
	if err != nil {
		return err
	}

	// ctx is canceled on Ctrl-C or SIGTERM, during startup or while serving.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	catalogue, err := groupie.LoadCatalogue(startupCtx, &http.Client{Timeout: clientTimeout}, apiBaseURL)
	cancelStartup()
	if err != nil {
		return fmt.Errorf("load catalogue: %w", err)
	}
	// A missing cache file is normal (first run). A broken one never stops
	// the server: start empty and let the warm-up fill it again.
	cached, err := groupie.LoadGeocache(geocoderCacheFile)
	if err != nil {
		logger.Printf("ignoring geocache.json: %v", err)
		cached = map[string]groupie.Coordinates{}
	}

	config := groupie.GeocoderConfig{
		Client:      &http.Client{Timeout: geocoderTimeout},
		BaseURL:     geocoderBaseURL,
		UserAgent:   geocoderUserAgent,
		MinInterval: geocoderMinInterval,
		CachePath:   geocoderCacheFile,
	}

	geocoder, err := groupie.NewGeocoder(config, cached)
	if err != nil {
		return fmt.Errorf("create geocoder: %w", err)
	}

	keys := catalogue.FilterOptions().Locations
	known := 0
	for _, key := range keys {
		if _, ok := cached[key]; ok {
			known++
		}
	}

	logger.Printf("geocoding warm-up: %d of %d locations already cached", known, len(keys))

	// The warm-up runs in the background: the server starts listening at once
	// and visitors go first (WarmUp waits for them). It stops when ctx is
	// canceled; warmUpDone is closed when it has returned.
	warmUpDone := make(chan struct{})
	go func() {
		defer close(warmUpDone)
		report := geocoder.WarmUp(ctx, keys)
		if ctx.Err() != nil {
			logger.Print("geocoding warm-up stopped")
		} else {
			logger.Printf("geocoding warm-up done: %d found, %d not found, %d failed", report.Found, report.NotFound, report.Failed)
		}
	}()

	handler, err := web.NewHandler(templates, catalogue, geocoder, "web/static", logger)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ErrorLog:          logger,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.ListenAndServe()
	}()
	logger.Printf("Groupie Tracker listening on http://localhost%s", server.Addr)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	// Wait for the warm-up so the process never exits in the middle of
	// writing geocache.json.
	<-warmUpDone
	return nil
}
