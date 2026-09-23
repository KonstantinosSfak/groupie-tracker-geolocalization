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

	w.Header().Set("Content-Type", "text/html; charset = utf-8")

	w.WriteHeader(data.Status)
	_, _ = w.Write(rendered.Bytes())
}
