package web

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func assertSecurityHeaders(t *testing.T, header http.Header) {
	t.Helper()
	for _, want := range []struct {
		name  string
		value string
	}{
		{name: "X-Content-Type-Options", value: "nosniff"},
		{name: "Referrer-Policy", value: "strict-origin-when-cross-origin"},
		{name: "X-Frame-Options", value: "DENY"},
	} {
		if got := header.Values(want.name); len(got) != 1 || got[0] != want.value {
			t.Errorf("%s = %q, want one value %q", want.name, got, want.value)
		}
	}
}

func TestSecurityHeadersSuccess(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "empty response"},
		{name: "implicit 200", body: "artist details"},
		{name: "explicit status and body", status: http.StatusAccepted, body: "accepted"},
		{name: "explicit status without body", status: http.StatusNoContent},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/artists/17", nil)
			calls := 0
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r != request {
					t.Error("middleware did not forward the original request")
				}
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Header().Set("X-Test-Header", "preserved")
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				if tt.body != "" {
					_, _ = w.Write([]byte(tt.body))
				}
			})
			recorder := httptest.NewRecorder()

			securityHeaders(next).ServeHTTP(recorder, request)

			response := recorder.Result()
			defer response.Body.Close()
			// Result snapshots the headers sent at commitment. Reading recorder.Header()
			// instead could hide a bug that sets security headers after the body.
			assertSecurityHeaders(t, response.Header)
			wantStatus := tt.status
			if wantStatus == 0 {
				wantStatus = http.StatusOK
			}
			if response.StatusCode != wantStatus {
				t.Errorf("status = %d, want %d", response.StatusCode, wantStatus)
			}
			if got := recorder.Body.String(); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
			if got := response.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
				t.Errorf("Content-Type = %q, want the handler's text/plain type", got)
			}
			if got := response.Header.Get("X-Test-Header"); got != "preserved" {
				t.Errorf("X-Test-Header = %q, want preserved", got)
			}
			if calls != 1 {
				t.Errorf("next handler called %d times, want 1", calls)
			}
		})
	}
}

func TestSecurityHeadersClientErrors(t *testing.T) {
	templates := artistTestTemplates(t)
	for _, tt := range []struct {
		name    string
		method  string
		path    string
		status  int
		heading string
		allow   string
	}{
		{
			name: "malformed artist ID", method: http.MethodGet, path: "/artists/abc",
			status: http.StatusBadRequest, heading: "Invalid artist ID",
		},
		{
			name: "absent artist", method: http.MethodGet, path: "/artists/17",
			status: http.StatusNotFound, heading: "Artist not found",
		},
		{
			name: "unknown route", method: http.MethodGet, path: "/unknown",
			status: http.StatusNotFound, heading: "Page not found",
		},
		{
			name: "unsupported method", method: http.MethodPost, path: "/artists/17",
			status: http.StatusMethodNotAllowed, heading: "Method not allowed", allow: http.MethodGet,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Exercise real client-error rendering without central router integration.
			next := &artistHandler{finder: &fakeArtistFinder{}, templates: templates}
			recorder := httptest.NewRecorder()

			securityHeaders(next).ServeHTTP(recorder, httptest.NewRequest(tt.method, tt.path, nil))

			response := recorder.Result()
			defer response.Body.Close()
			assertSecurityHeaders(t, response.Header)
			if response.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.status)
			}
			if got := response.Header.Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
			errorTestContentType(t, response.Header.Get("Content-Type"), "text/html")
			if body := recorder.Body.String(); !strings.Contains(body, tt.heading) || !strings.Contains(body, "</html>") {
				t.Errorf("response is missing the complete %q error page", tt.heading)
			}
		})
	}
}

func TestSecurityHeadersRecoveredPanics(t *testing.T) {
	const diagnostic = "/private/handler.go: private panic diagnostic"
	for _, tt := range []struct {
		name      string
		templates *Templates
		mediaType string
	}{
		{
			name: "standalone HTML", templates: recoveryTestTemplates(t), mediaType: "text/html",
		},
		{
			name: "missing error template", templates: &Templates{}, mediaType: "text/plain",
		},
		{
			name:      "error template fails after partial output",
			templates: &Templates{internalError: errorTestFailingTemplate(t, "internal-error")},
			mediaType: "text/plain",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				panic(diagnostic)
			})
			// Set security headers before recovery or the application can commit.
			handler := securityHeaders(recoverPanics(next, tt.templates, log.New(&logs, "", 0)))
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			response := recorder.Result()
			defer response.Body.Close()
			assertSecurityHeaders(t, response.Header)
			if response.StatusCode != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", response.StatusCode)
			}
			errorTestContentType(t, response.Header.Get("Content-Type"), tt.mediaType)
			body := recorder.Body.String()
			if tt.mediaType == "text/plain" {
				if body != "Internal Server Error\n" {
					t.Errorf("fallback body = %q, want %q", body, "Internal Server Error\n")
				}
			} else if !strings.Contains(body, "Something went wrong") || !strings.Contains(body, "</html>") {
				t.Error("response is missing the standalone recovery page")
			}
			if strings.Contains(body, diagnostic) {
				t.Error("recovery response exposes the panic diagnostic")
			}
			if !strings.Contains(logs.String(), diagnostic) {
				t.Error("panic diagnostic was not logged")
			}
		})
	}
}

func TestSecurityHeadersRenderFailure(t *testing.T) {
	templates := artistTestTemplates(t)
	templates.clientError = errorTestFailingTemplate(t, "base")
	next := &artistHandler{finder: &fakeArtistFinder{}, templates: templates}
	recorder := httptest.NewRecorder()

	securityHeaders(next).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/artists/abc", nil))

	response := recorder.Result()
	defer response.Body.Close()
	assertSecurityHeaders(t, response.Header)
	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", response.StatusCode)
	}
	errorTestContentType(t, response.Header.Get("Content-Type"), "text/html")
	body := recorder.Body.String()
	if !strings.Contains(body, "Something went wrong") || !strings.Contains(body, "</html>") {
		t.Error("response is missing the standalone internal-error page")
	}
	for _, unwanted := range []string{"PARTIAL-ERROR-HTML", "private failure diagnostic", "/private/template.go"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("error response exposes discarded output or diagnostics %q", unwanted)
		}
	}
}
