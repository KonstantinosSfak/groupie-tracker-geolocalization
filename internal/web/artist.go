package web

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"groupie-tracker/internal/groupie"
)

type concertPageData struct {
	Location    string
	LocationKey string
	Dates       []concertDate
}

type concertDate struct {
	Text     string
	DateTime string
	Stop     int
}

type artistDetailCard struct {
	Name         string
	ImageURL     string
	CreationYear int
	FirstAlbum   string
	Members      []string
	Concerts     []concertPageData
}

type artistPageData struct {
	Title     string
	Artist    artistDetailCard
	ShowCount int
}

type artistHandler struct {
	finder    ArtistFinder
	templates *Templates
}

func (h *artistHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	idText, matched := strings.CutPrefix(r.URL.Path, "/artists/")

	if !matched || idText == "" || strings.Contains(idText, "/") {
		renderClientError(w, h.templates, clientErrorPageData{
			Title:   "Page not found",
			Status:  http.StatusNotFound,
			Heading: "Page not found",
			Message: "The page you requested could not be found.",
		})
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		renderClientError(w, h.templates, clientErrorPageData{Title: "Method not allowed", Status: http.StatusMethodNotAllowed, Heading: "Method not allowed", Message: "Please use GET to view this page."})
		return
	}

	checkedId, err := strconv.Atoi(idText)

	if err != nil || checkedId <= 0 {
		renderClientError(w, h.templates, clientErrorPageData{
			Title:   "Invalid artist ID",
			Status:  http.StatusBadRequest,
			Heading: "Invalid artist ID",
			Message: "Please use a positive whole number for the artist ID.",
		})
		return
	}

	artist, found := h.finder.FindArtist(checkedId)

	if !found {
		renderClientError(w, h.templates, clientErrorPageData{
			Title:   "Artist not found",
			Status:  http.StatusNotFound,
			Heading: "Artist not found",
			Message: "Artist not found",
		})
		return
	}
	prepared := prepareArtistPage(artist)
	err = renderPage(w, h.templates.artist, "base", prepared)

	if err != nil {
		renderInternalError(w, h.templates.internalError)
	}
}

func prepareArtistPage(artist groupie.Artist) artistPageData {
	page := artistPageData{
		Title: artist.Name,
		Artist: artistDetailCard{
			Name:         artist.Name,
			ImageURL:     artist.ImageURL,
			CreationYear: artist.CreationYear,
			Members:      artist.Members,
			FirstAlbum:   artist.FirstAlbum.Format("Jan 2, 2006"),
		},
	}
	stops := tourOrder(artist.Concerts)
	for g, c := range artist.Concerts {

		concert := concertPageData{
			Location:    locationLabel(c.LocationKey),
			LocationKey: c.LocationKey,
		}
		for d, date := range c.Dates {
			concert.Dates = append(concert.Dates, concertDate{
				Text:     date.Format("Jan 2, 2006"),
				DateTime: date.Format("2006-01-02"),
				Stop:     stops[g][d],
			})

		}
		page.Artist.Concerts = append(page.Artist.Concerts, concert)
		page.ShowCount += len(c.Dates)
	}

	return page
}

// tourOrder gives every concert date its 1-based Stop: its position in the
// whole tour, not in its card. All dates are sorted together; dates on the
// same day are ordered by location key, so the numbering never depends on
// input order. The result has the cards' shape: result[g][d] is the Stop of
// concerts[g].Dates[d].
func tourOrder(concerts []groupie.ConcertGroup) [][]int {
	type stop struct {
		g    int
		d    int
		date time.Time
		key  string
	}
	result := make([][]int, len(concerts))
	var stops []stop

	for g, c := range concerts {
		result[g] = make([]int, len(c.Dates))
		for d, date := range c.Dates {
			stops = append(stops, stop{
				g:    g,
				d:    d,
				date: date,
				key:  c.LocationKey,
			})
		}
	}
	slices.SortFunc(stops, func(a, b stop) int {
		if a.date.Compare(b.date) != 0 {
			return a.date.Compare(b.date)
		}
		return strings.Compare(a.key, b.key)
	})

	// stops is in tour order now; the g and d kept from the flatten put
	// each number back in its card.
	for i, s := range stops {
		result[s.g][s.d] = i + 1
	}
	return result
}
