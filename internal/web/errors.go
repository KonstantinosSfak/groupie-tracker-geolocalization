package web

import (
	"bytes"
	"net/http"
)

type clientErrorPageData struct {
	Title   string
	Status  int
	Heading string
	Message string
}

func renderClientError(w http.ResponseWriter, templates *Templates, data clientErrorPageData) {
	var rendered bytes.Buffer

	err := templates.clientError.ExecuteTemplate(&rendered, "base", data)

	if err != nil {
		renderInternalError(w, templates.internalError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	w.WriteHeader(data.Status)
	_, _ = w.Write(rendered.Bytes())
}

func renderNotFound(w http.ResponseWriter, templates *Templates) {
	renderClientError(w, templates, clientErrorPageData{
		Title:   "Page not found",
		Status:  http.StatusNotFound,
		Heading: "Page not found",
		Message: "The page you requested could not be found.",
	})
}

func renderMethodNotAllowed(w http.ResponseWriter, templates *Templates) {
	w.Header().Set("Allow", http.MethodGet)
	renderClientError(w, templates, clientErrorPageData{
		Title:   "Method not allowed",
		Status:  http.StatusMethodNotAllowed,
		Heading: "Method not allowed",
		Message: "Please use GET to view this page.",
	})
}
