package web

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"unicode"

	"groupie-tracker/internal/groupie"
)

type homeStat struct {
	Value int
	Label string
}

type artistCard struct {
	ID           int
	Name         string
	ImageURL     string
	CreationYear int
	MemberCount  int
}

type filterOption struct {
	Value    string
	Label    string
	Selected bool
}

type homePageData struct {
	Title             string
	Query             string
	Stats             []homeStat
	ResultCount       int
	Artists           []artistCard
	ActiveFilters     []activeFilter
	HasActiveCriteria bool
	MemberOptions     []filterOption
	LocationOptions   []filterOption
	YearBounds        groupie.YearBounds
	Filters           yearFilterValues
}

type yearFilterValues struct {
	CreationMin string
	CreationMax string
	AlbumMin    string
	AlbumMax    string
}

// NewHandler assembles every route behind the middleware chain. Request
// order: logging -> security headers -> panic recovery -> router.
func NewHandler(templates *Templates, catalogue Catalogue, locator Locator, staticDir string, logger *log.Logger) (http.Handler, error) {
	if templates == nil || catalogue == nil || locator == nil || logger == nil {
		return nil, fmt.Errorf("handler requires templates, catalogue, locator and logger")
	}
	info, err := os.Stat(staticDir)
	if err != nil {
		return nil, fmt.Errorf("inspect static directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("static path is not a directory")
	}
	search, err := NewSearchHandler(templates, catalogue)
	if err != nil {
		return nil, err
	}
	suggestions, err := NewSuggestionsHandler(catalogue)
	if err != nil {
		return nil, err
	}

	geocode, err := NewGeocodeHandler(catalogue, locator, logger)
	if err != nil {
		return nil, err
	}
	artist := &artistHandler{finder: catalogue, templates: templates}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			renderNotFound(w, templates)
			return
		}
		if r.Method != http.MethodGet {
			renderMethodNotAllowed(w, templates)
			return
		}
		result := catalogue.AllArtists()
		data := prepareHomePage(result, catalogue.FilterOptions())
		if err := renderPage(w, templates.home, "base", data); err != nil {
			renderInternalError(w, templates.internalError)
		}
	})
	// "/artists" is registered as well as "/artists/" so the mux does not
	// answer the bare path with its own redirect; the artist handler owns both.
	mux.Handle("/artists", artist)
	mux.Handle("/artists/", artist)
	mux.Handle("/search", search)
	mux.Handle("/api/search/suggestions", suggestions)
	mux.Handle("/api/geocode", geocode)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.Handle("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			renderMethodNotAllowed(w, templates)
			return
		}
		http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))).ServeHTTP(w, r)
	}))

	return requestLogging(securityHeaders(recoverPanics(mux, templates, logger)), logger), nil
}

func prepareHomePage(result groupie.Result, options groupie.FilterOptions) homePageData {
	cards := make([]artistCard, 0, len(result.Artists))
	for _, artist := range result.Artists {
		cards = append(cards, artistCard{
			ID:           artist.ID,
			Name:         artist.Name,
			ImageURL:     artist.ImageURL,
			CreationYear: artist.CreationYear,
			MemberCount:  artist.MemberCount,
		})
	}
	members := make([]filterOption, 0, len(options.MemberCounts))
	for _, count := range options.MemberCounts {
		label := fmt.Sprintf("%d members", count)
		if count == 1 {
			label = "1 member"
		}
		members = append(members, filterOption{Value: fmt.Sprint(count), Label: label})
	}
	locations := make([]filterOption, 0, len(options.Locations))
	for _, key := range options.Locations {
		locations = append(locations, filterOption{Value: key, Label: locationLabel(key)})
	}
	return homePageData{
		Title: "Discover artists",
		Stats: []homeStat{
			{Value: result.Statistics.Shows, Label: "shows"},
			{Value: result.Statistics.Locations, Label: "locations"},
			{Value: result.Statistics.Countries, Label: "countries"},
			{Value: len(result.Artists), Label: "bands"},
		},
		ResultCount:     len(result.Artists),
		Artists:         cards,
		MemberOptions:   members,
		LocationOptions: locations,
		YearBounds:      options.YearBounds,
	}
}

func locationLabel(key string) string {
	parts := strings.SplitN(key, "-", 2)
	for i, part := range parts {
		words := strings.Fields(strings.ReplaceAll(part, "_", " "))
		for j, word := range words {
			runes := []rune(word)
			runes[0] = unicode.ToUpper(runes[0])
			words[j] = string(runes)
		}
		parts[i] = strings.Join(words, " ")
	}
	if len(parts) == 2 {
		switch strings.ToLower(parts[1]) {
		case "usa", "uk":
			parts[1] = strings.ToUpper(parts[1])
		}
		return parts[0] + ", " + parts[1]
	}
	return parts[0]
}

func renderPage(w http.ResponseWriter, page *template.Template, name string, data any) error {
	var rendered bytes.Buffer
	if err := page.ExecuteTemplate(&rendered, name, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(rendered.Bytes())
	return nil
}

func renderInternalError(w http.ResponseWriter, page *template.Template) {
	var rendered bytes.Buffer
	if page == nil || page.ExecuteTemplate(&rendered, "internal-error", nil) != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write(rendered.Bytes())
}

func methodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", http.MethodGet)
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}
