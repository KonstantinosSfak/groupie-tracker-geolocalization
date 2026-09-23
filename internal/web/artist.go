package web

import (
	"net/http"
)

type artistHandler struct {
	finder    ArtistFinder
	templates *Templates
}

func (h *artistHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		renderClientError(w, h.templates, clientErrorPageData{Title: "Method not allowed", Status: http.StatusMethodNotAllowed, Heading: "Method not allowed", Message: "Please use GET to view this page."})
		return
	}
}
