package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"groupie-tracker/internal/groupie"
	"groupie-tracker/internal/web"
)

type fixtureCatalogue struct {
	result  groupie.Result
	options groupie.FilterOptions
}

func (catalogue fixtureCatalogue) AllArtists() groupie.Result {
	return groupie.Result{
		Artists:    append([]groupie.ArtistSummary(nil), catalogue.result.Artists...),
		Statistics: catalogue.result.Statistics,
	}
}

func (catalogue fixtureCatalogue) FilterOptions() groupie.FilterOptions {
	return groupie.FilterOptions{
		YearBounds:   catalogue.options.YearBounds,
		MemberCounts: append([]int(nil), catalogue.options.MemberCounts...),
		Locations:    append([]string(nil), catalogue.options.Locations...),
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	templates, err := web.LoadTemplates("web/templates")
	if err != nil {
		return err
	}

	fixture, err := os.ReadFile("testdata/home.json")
	if err != nil {
		return fmt.Errorf("read foundation catalogue fixture: %w", err)
	}
	var preview struct {
		Result        groupie.Result
		FilterOptions groupie.FilterOptions
	}
	if err := json.Unmarshal(fixture, &preview); err != nil {
		return fmt.Errorf("decode foundation catalogue fixture: %w", err)
	}
	if len(preview.Result.Artists) == 0 {
		return fmt.Errorf("foundation catalogue fixture contains no artists")
	}
	bounds := preview.FilterOptions.YearBounds
	if bounds.CreationMin <= 0 || bounds.AlbumMin <= 0 ||
		bounds.CreationMin > bounds.CreationMax || bounds.AlbumMin > bounds.AlbumMax {
		return fmt.Errorf("foundation catalogue fixture has invalid year bounds")
	}

	handler, err := web.NewFoundationHandler(templates, fixtureCatalogue{
		result: preview.Result, options: preview.FilterOptions,
	}, "web/static")
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Groupie Tracker foundation preview listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve foundation preview: %w", err)
	}
	return nil
}
