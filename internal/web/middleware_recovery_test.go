package web

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Only the standalone error template is available: recovery cannot rely on base.
func recoveryTestTemplates(t *testing.T) *Templates {
	t.Helper()
	page, err := template.ParseFiles(filepath.Join("..", "..", "web", "templates", "internal-error.html"))
	if err != nil {
		t.Fatalf("parse internal-error template: %v", err)
	}
	return &Templates{internalError: page}
}

func TestRecoverPanicsBeforeWrite(t *testing.T) {
	const diagnostic = "/private/handler.go:73: private panic diagnostic"
	for _, headerOnly := range []bool{false, true} {
		name := "before any output"
		if headerOnly {
			name = "after setting headers only"
		}
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if headerOnly {
					w.Header().Set("Content-Type", "application/json")
				}
				panic(diagnostic)
			})
			handler := recoverPanics(next, recoveryTestTemplates(t), log.New(&logs, "", 0))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			if response.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", response.Code)
			}
			errorTestContentType(t, response.Result().Header.Get("Content-Type"), "text/html")
			body := response.Body.String()
			for _, want := range []string{
				"<!DOCTYPE html>", "Something went wrong",
				"<p class=\"error-code\">500</p>", "Please try again later.", "</html>",
			} {
				if !strings.Contains(body, want) {
					t.Errorf("recovery page does not contain %q", want)
				}
			}
			for _, unwanted := range []string{diagnostic, "/private/", "private panic diagnostic"} {
				if strings.Contains(body, unwanted) {
					t.Errorf("recovery page exposes %q", unwanted)
				}
			}
			if strings.Count(body, "<!DOCTYPE html>") != 1 {
				t.Error("recovery must produce one complete HTML document")
			}
			if count := strings.Count(logs.String(), diagnostic); count != 1 {
				t.Errorf("panic diagnostic logged %d times, want 1; log: %q", count, logs.String())
			}
		})
	}
}

func TestRecoverPanicsPlainTextFallback(t *testing.T) {
	const diagnostic = "private fallback panic"
	for _, tt := range []struct {
		name string
		page *template.Template
	}{
		{name: "missing internal-error template"},
		{name: "template fails after partial output", page: errorTestFailingTemplate(t, "internal-error")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				panic(diagnostic)
			})
			handler := recoverPanics(next, &Templates{internalError: tt.page}, log.New(&logs, "", 0))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			if response.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", response.Code)
			}
			errorTestContentType(t, response.Result().Header.Get("Content-Type"), "text/plain")
			// Exact output excludes the panic, template diagnostics, and partial HTML.
			if got := response.Body.String(); got != "Internal Server Error\n" {
				t.Errorf("fallback body = %q, want %q", got, "Internal Server Error\n")
			}
			if !strings.Contains(logs.String(), diagnostic) {
				t.Errorf("log does not contain panic diagnostic: %q", logs.String())
			}
		})
	}
}

func TestRecoverPanicsNormalResponse(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
		header bool
	}{
		{name: "empty response"},
		{name: "headers only", header: true},
		{name: "explicit status only", status: http.StatusNoContent, header: true},
		{name: "implicit 200 with body", body: "artist details", header: true},
		{name: "explicit status with body", status: http.StatusAccepted, body: "accepted", header: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			request := httptest.NewRequest(http.MethodGet, "/artists/17", nil)
			calls := 0
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r != request {
					t.Error("middleware did not forward the original request")
				}
				if tt.header {
					w.Header().Set("X-Test-Header", "preserved")
				}
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				if tt.body != "" {
					_, _ = w.Write([]byte(tt.body))
				}
			})
			handler := recoverPanics(next, recoveryTestTemplates(t), log.New(&logs, "", 0))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			wantStatus := tt.status
			if wantStatus == 0 {
				wantStatus = http.StatusOK
			}
			if response.Code != wantStatus {
				t.Errorf("status = %d, want %d", response.Code, wantStatus)
			}
			if got := response.Body.String(); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
			if tt.header && response.Result().Header.Get("X-Test-Header") != "preserved" {
				t.Error("middleware lost the handler's header")
			}
			if calls != 1 {
				t.Errorf("next handler called %d times, want 1", calls)
			}
			if logs.Len() != 0 {
				t.Errorf("normal request produced a panic log: %q", logs.String())
			}
		})
	}
}

func TestRecoverPanicsAfterCommit(t *testing.T) {
	const diagnostic = "private panic after commit"
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "explicit status only", status: http.StatusNoContent},
		{name: "implicit 200 from body", body: "partial response"},
		{name: "explicit status and body", status: http.StatusAccepted, body: "accepted response"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				if tt.body != "" {
					_, _ = w.Write([]byte(tt.body))
				}
				panic(diagnostic)
			})
			handler := recoverPanics(next, recoveryTestTemplates(t), log.New(&logs, "", 0))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			wantStatus := tt.status
			if wantStatus == 0 {
				wantStatus = http.StatusOK
			}
			if response.Code != wantStatus {
				t.Errorf("committed status = %d, want %d", response.Code, wantStatus)
			}
			// A second error document or plain-text fallback must not be appended.
			if got := response.Body.String(); got != tt.body {
				t.Errorf("committed body = %q, want %q", got, tt.body)
			}
			errorTestContentType(t, response.Result().Header.Get("Content-Type"), "text/plain")
			if count := strings.Count(logs.String(), diagnostic); count != 1 {
				t.Errorf("panic diagnostic logged %d times, want 1; log: %q", count, logs.String())
			}
		})
	}
}

func TestRecoverPanicsCommitmentIsPerRequest(t *testing.T) {
	var logs bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/written":
			_, _ = w.Write([]byte("normal response"))
		case "/panic":
			panic("second request panic")
		}
	})
	handler := recoverPanics(next, recoveryTestTemplates(t), log.New(&logs, "", 0))

	// Reuse one middleware instance. A previous response must not suppress recovery.
	for _, tt := range []struct {
		path   string
		status int
		body   string
	}{
		{path: "/written", status: http.StatusOK, body: "normal response"},
		{path: "/panic", status: http.StatusInternalServerError, body: "Something went wrong"},
		{path: "/empty", status: http.StatusOK},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if response.Code != tt.status {
			t.Errorf("%s status = %d, want %d", tt.path, response.Code, tt.status)
		}
		if tt.status == http.StatusInternalServerError {
			if !strings.Contains(response.Body.String(), tt.body) {
				t.Errorf("%s is missing the recovery page", tt.path)
			}
		} else if got := response.Body.String(); got != tt.body {
			t.Errorf("%s body = %q, want %q", tt.path, got, tt.body)
		}
	}
	if count := strings.Count(logs.String(), "second request panic"); count != 1 {
		t.Errorf("second request panic logged %d times, want 1", count)
	}
}

// ResponseRecorder treats the first 1xx as final. This spy records every
// forwarded status instead, including any incorrectly repeated final status.
type recoveryTestWriter struct {
	header   http.Header
	statuses []int
	body     bytes.Buffer
	writeN   int
	writeErr error
}

func (w *recoveryTestWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *recoveryTestWriter) WriteHeader(status int) {
	w.statuses = append(w.statuses, status)
}

func (w *recoveryTestWriter) Write(body []byte) (int, error) {
	_, _ = w.body.Write(body)
	if w.writeErr != nil {
		return w.writeN, w.writeErr
	}
	return len(body), nil
}

func TestRecoveryResponseWriterInformationalStatuses(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "implicit final status"
		if explicit {
			name = "explicit final status"
		}
		t.Run(name, func(t *testing.T) {
			underlying := &recoveryTestWriter{}
			writer := &recoveryResponseWriter{ResponseWriter: underlying}
			writer.WriteHeader(http.StatusContinue)
			writer.WriteHeader(http.StatusEarlyHints)
			finalStatus := http.StatusOK
			if explicit {
				finalStatus = http.StatusCreated
				writer.WriteHeader(finalStatus)
			}
			for _, body := range []string{"first", " second"} {
				n, err := writer.Write([]byte(body))
				if n != len(body) || err != nil {
					t.Fatalf("Write = (%d, %v), want (%d, nil)", n, err, len(body))
				}
			}
			writer.WriteHeader(http.StatusInternalServerError)
			writer.WriteHeader(http.StatusEarlyHints)

			wantStatuses := []int{http.StatusContinue, http.StatusEarlyHints, finalStatus}
			if !reflect.DeepEqual(underlying.statuses, wantStatuses) {
				t.Errorf("forwarded statuses = %v, want %v", underlying.statuses, wantStatuses)
			}
			if got := underlying.body.String(); got != "first second" {
				t.Errorf("forwarded body = %q, want %q", got, "first second")
			}
		})
	}
}

func TestRecoverPanicsAfterInformationalStatus(t *testing.T) {
	var logs bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		panic("panic after early hints")
	})
	handler := recoverPanics(next, recoveryTestTemplates(t), log.New(&logs, "", 0))
	response := &recoveryTestWriter{}

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

	wantStatuses := []int{http.StatusEarlyHints, http.StatusInternalServerError}
	if !reflect.DeepEqual(response.statuses, wantStatuses) {
		t.Errorf("forwarded statuses = %v, want %v", response.statuses, wantStatuses)
	}
	if !strings.Contains(response.body.String(), "Something went wrong") {
		t.Error("informational status incorrectly prevented the recovery page")
	}
	if strings.Contains(response.body.String(), "panic after early hints") {
		t.Error("recovery page contains the panic diagnostic")
	}
	if !strings.Contains(logs.String(), "panic after early hints") {
		t.Error("panic after informational status was not logged")
	}
}

func TestRecoveryResponseWriterReturnsWriteError(t *testing.T) {
	writeErr := errors.New("client connection write failure")
	underlying := &recoveryTestWriter{writeN: 3, writeErr: writeErr}
	writer := &recoveryResponseWriter{ResponseWriter: underlying}

	n, err := writer.Write([]byte("response body"))

	if n != 3 || err != writeErr {
		t.Errorf("Write = (%d, %v), want (3, %v)", n, err, writeErr)
	}
	if got := underlying.body.String(); got != "response body" {
		t.Errorf("forwarded body = %q, want %q", got, "response body")
	}
	// Even a partial failed write has already selected the final response status.
	writer.WriteHeader(http.StatusInternalServerError)
	if !reflect.DeepEqual(underlying.statuses, []int{http.StatusOK}) {
		t.Errorf("forwarded statuses = %v, want [200]", underlying.statuses)
	}
}
