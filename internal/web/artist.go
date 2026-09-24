package web

import (
	"groupie-tracker/internal/groupie"
	"net/http"
	"strconv"
	"strings"
)

type concertPageData struct {
	Location string
	Dates    []string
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

	for _, c := range artist.Concerts {

		concert := concertPageData{
			Location: locationLabel(c.LocationKey),
		}
		for _, d := range c.Dates {
			concert.Dates = append(concert.Dates, d.Format("Jan 2, 2006"))

		}
		page.Artist.Concerts = append(page.Artist.Concerts, concert)
		page.ShowCount += len(c.Dates)
	}

	return page
}
