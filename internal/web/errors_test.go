package web

import (
	"errors"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderClientErrorStatusAndPage(t *testing.T) {
	loaded, err := LoadTemplates(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}

	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusMethodNotAllowed} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			data := clientErrorPageData{
				Title:   http.StatusText(status),
				Status:  status,
				Heading: http.StatusText(status),
				Message: "Please return to the artist list and try again.",
			}
			recorder := httptest.NewRecorder()

			renderClientError(recorder, loaded, data)

			if recorder.Code != status {
				t.Errorf("status = %d, want %d", recorder.Code, status)
			}
			errorTestContentType(t, recorder.Header().Get("Content-Type"), "text/html")
			body := recorder.Body.String()
			for _, want := range []string{
				"<!DOCTYPE html>",
				"<title>" + data.Title + " · Groupie Tracker</title>",
				`<main id="main-content">`,
				fmt.Sprintf(`<p class="error-code">%d</p>`, status),
				`<h1 id="error-heading">` + data.Heading + `</h1>`,
				data.Message,
				`href="/">Back to all artists</a>`,
				"</html>",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("client-error page does not contain %q", want)
				}
			}
			if count := strings.Count(body, "<main"); count != 1 {
				t.Errorf("main landmark count = %d, want 1", count)
			}
		})
	}
}

func TestRenderClientErrorEscapesData(t *testing.T) {
	loaded, err := LoadTemplates(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	data := clientErrorPageData{
		Title:   "<script>title()</script>",
		Status:  http.StatusBadRequest,
		Heading: "<img src=x onerror=heading()>",
		Message: "<svg onload=message()> & try again",
	}
	recorder := httptest.NewRecorder()

	renderClientError(recorder, loaded, data)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	body := recorder.Body.String()
	for _, text := range []string{data.Title, data.Heading, data.Message} {
		if strings.Contains(body, text) {
			t.Errorf("client-error page contains unescaped data %q", text)
		}
		if escaped := template.HTMLEscapeString(text); !strings.Contains(body, escaped) {
			t.Errorf("client-error page does not contain escaped data %q", escaped)
		}
	}
}

func TestRenderClientErrorFailureUsesBufferedInternalError(t *testing.T) {
	loaded, err := LoadTemplates(filepath.Join("..", "..", "web", "templates"))
	if err != nil {
		t.Fatalf("load templates: %v", err)
	}
	loaded.clientError = errorTestFailingTemplate(t, "base")
	recorder := httptest.NewRecorder()

	renderClientError(recorder, loaded, clientErrorPageData{
		Title:   "Page not found",
		Status:  http.StatusNotFound,
		Heading: "Page not found",
		Message: "This page could not be found.",
	})

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", recorder.Code)
	}
	errorTestContentType(t, recorder.Header().Get("Content-Type"), "text/html")
	body := recorder.Body.String()
	for _, want := range []string{"<!DOCTYPE html>", "Something went wrong", `<p class="error-code">500</p>`, "</html>"} {
		if !strings.Contains(body, want) {
			t.Errorf("internal-error page does not contain %q", want)
		}
	}
	for _, unwanted := range []string{"PARTIAL-ERROR-HTML", "private failure diagnostic", "/private/template.go", "Page not found"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("internal-error page exposes discarded output or diagnostics %q", unwanted)
		}
	}
	if count := strings.Count(body, "<!DOCTYPE html>"); count != 1 {
		t.Errorf("HTML document count = %d, want 1", count)
	}
}

func TestRenderInternalErrorWithoutBaseTemplate(t *testing.T) {
	page, err := template.ParseFiles(filepath.Join("..", "..", "web", "templates", "internal-error.html"))
	if err != nil {
		t.Fatalf("parse standalone internal-error template: %v", err)
	}
	recorder := httptest.NewRecorder()

	renderInternalError(recorder, page)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", recorder.Code)
	}
	errorTestContentType(t, recorder.Header().Get("Content-Type"), "text/html")
	body := recorder.Body.String()
	for _, want := range []string{
		"<!DOCTYPE html>",
		"Something went wrong",
		"Please try again later.",
		`<p class="error-code">500</p>`,
		`href="/">Back to all artists</a>`,
		"</html>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("standalone internal-error page does not contain %q", want)
		}
	}
}

func TestRenderInternalErrorPlainTextFallback(t *testing.T) {
	for _, tt := range []struct {
		name string
		page *template.Template
	}{
		{name: "nil template"},
		{name: "execution failure after partial output", page: errorTestFailingTemplate(t, "internal-error")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			renderInternalError(recorder, tt.page)

			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", recorder.Code)
			}
			errorTestContentType(t, recorder.Header().Get("Content-Type"), "text/plain")
			// Exact output also excludes partially rendered HTML and template diagnostics.
			if body := recorder.Body.String(); body != "Internal Server Error\n" {
				t.Errorf("fallback body = %q, want %q", body, "Internal Server Error\n")
			}
		})
	}
}

func errorTestFailingTemplate(t *testing.T, name string) *template.Template {
	t.Helper()
	page, err := template.New(name).Funcs(template.FuncMap{
		"fail": func() (string, error) {
			return "", errors.New("/private/template.go:73: private failure diagnostic")
		},
	}).Parse("PARTIAL-ERROR-HTML{{fail}}")
	if err != nil {
		t.Fatalf("parse failing template: %v", err)
	}
	return page
}

func errorTestContentType(t *testing.T, header, want string) {
	t.Helper()
	mediaType, params, err := mime.ParseMediaType(header)
	if err != nil {
		t.Fatalf("parse Content-Type %q: %v", header, err)
	}
	if mediaType != want || !strings.EqualFold(params["charset"], "utf-8") {
		t.Errorf("Content-Type = %q, want %s with UTF-8 charset", header, want)
	}
}
