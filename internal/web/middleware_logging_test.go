package web

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type requestLogEntry struct {
	method       string
	path         string
	status       int
	bytesWritten int
	elapsed      time.Duration
}

func readRequestLog(t *testing.T, output string) requestLogEntry {
	t.Helper()
	if strings.Count(output, "\n") != 1 || !strings.HasSuffix(output, "\n") {
		t.Fatalf("want one complete request log line, got %q", output)
	}
	var entry requestLogEntry
	var duration string
	n, err := fmt.Sscanf(output,
		"method=%q path=%q status=%d bytesWritten=%d elapsedTime=%s",
		&entry.method, &entry.path, &entry.status, &entry.bytesWritten, &duration)
	if err != nil || n != 5 {
		t.Fatalf("parse request log %q: read %d fields, error %v", output, n, err)
	}
	entry.elapsed, err = time.ParseDuration(duration)
	if err != nil || entry.elapsed < 0 {
		t.Fatalf("elapsedTime = %q, want a valid nonnegative duration: %v", duration, err)
	}
	return entry
}

func assertRequestLog(t *testing.T, entry requestLogEntry, method, path string, status, size int) {
	t.Helper()
	if entry.method != method || entry.path != path || entry.status != status || entry.bytesWritten != size {
		t.Errorf("log = method %q path %q status %d bytes %d; want %q %q %d %d",
			entry.method, entry.path, entry.status, entry.bytesWritten, method, path, status, size)
	}
}

func TestRequestLoggingResponses(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		chunks []string
	}{
		{name: "empty response"},
		{name: "implicit 200 and multiple UTF-8 writes", chunks: []string{"hello ", "κόσμε"}},
		{name: "explicit success", status: http.StatusCreated, chunks: []string{"created"}},
		{name: "no content", status: http.StatusNoContent},
		{name: "bad request", status: http.StatusBadRequest, chunks: []string{"bad request"}},
		{name: "not found", status: http.StatusNotFound, chunks: []string{"not found"}},
		{name: "method not allowed", status: http.StatusMethodNotAllowed, chunks: []string{"use GET"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			request := httptest.NewRequest(http.MethodGet, "/artists/17", nil)
			calls := 0
			var handlerDuration time.Duration
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				started := time.Now()
				defer func() { handlerDuration = time.Since(started) }()
				calls++
				if r != request {
					t.Error("middleware did not forward the original request")
				}
				if logs.Len() != 0 {
					t.Error("request was logged before the handler finished")
				}
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Header().Set("X-Test-Header", "preserved")
				if tt.status == http.StatusMethodNotAllowed {
					w.Header().Set("Allow", http.MethodGet)
				}
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				for _, chunk := range tt.chunks {
					n, err := w.Write([]byte(chunk))
					if n != len(chunk) || err != nil {
						t.Errorf("Write = (%d, %v), want (%d, nil)", n, err, len(chunk))
					}
				}
			})
			recorder := httptest.NewRecorder()
			handler := requestLogging(next, log.New(&logs, "", 0))

			started := time.Now()
			handler.ServeHTTP(recorder, request)
			totalDuration := time.Since(started)

			response := recorder.Result()
			defer response.Body.Close()
			wantStatus := tt.status
			if wantStatus == 0 {
				wantStatus = http.StatusOK
			}
			wantBody := strings.Join(tt.chunks, "")
			if response.StatusCode != wantStatus || recorder.Body.String() != wantBody {
				t.Errorf("response = (%d, %q), want (%d, %q)",
					response.StatusCode, recorder.Body.String(), wantStatus, wantBody)
			}
			if response.Header.Get("X-Test-Header") != "preserved" {
				t.Error("middleware lost the handler's header")
			}
			errorTestContentType(t, response.Header.Get("Content-Type"), "text/plain")
			if tt.status == http.StatusMethodNotAllowed && response.Header.Get("Allow") != http.MethodGet {
				t.Error("middleware lost Allow: GET")
			}
			if calls != 1 {
				t.Errorf("next handler called %d times, want 1", calls)
			}
			entry := readRequestLog(t, logs.String())
			assertRequestLog(t, entry, request.Method, request.URL.Path, wantStatus, len(wantBody))
			// Compare nested measurements without sleeps or an exact duration.
			if entry.elapsed < handlerDuration || entry.elapsed > totalDuration {
				t.Errorf("logged duration %v is outside handler/request bounds [%v, %v]",
					entry.elapsed, handlerDuration, totalDuration)
			}
		})
	}
}

func TestRequestLoggingOmitsQueryAndEscapesPath(t *testing.T) {
	for _, target := range []string{
		"/search?query=PRIVATE-SEARCH-TERM&token=PRIVATE-TOKEN",
		"/artists/%22quoted%22%0Aforged?query=PRIVATE-SEARCH-TERM&token=PRIVATE-TOKEN",
	} {
		t.Run(target, func(t *testing.T) {
			var logs bytes.Buffer
			request := httptest.NewRequest(http.MethodPost, target, nil)
			handler := requestLogging(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}), log.New(&logs, "", 0))

			handler.ServeHTTP(httptest.NewRecorder(), request)

			entry := readRequestLog(t, logs.String())
			assertRequestLog(t, entry, request.Method, request.URL.Path, http.StatusNoContent, 0)
			for _, unwanted := range []string{"PRIVATE-SEARCH-TERM", "PRIVATE-TOKEN", request.URL.RawQuery} {
				if strings.Contains(logs.String(), unwanted) {
					t.Errorf("log exposes query data %q", unwanted)
				}
			}
		})
	}
}

func TestRequestLoggingPartialWrite(t *testing.T) {
	var logs bytes.Buffer
	writeErr := errors.New("connection write failure")
	underlying := &recoveryTestWriter{}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, err := w.Write([]byte("first"))
		if n != 5 || err != nil {
			t.Fatalf("first Write = (%d, %v), want (5, nil)", n, err)
		}
		underlying.writeN, underlying.writeErr = 2, writeErr
		n, err = w.Write([]byte("second"))
		if n != 2 || err != writeErr {
			t.Errorf("second Write = (%d, %v), want (2, %v)", n, err, writeErr)
		}
		w.WriteHeader(http.StatusInternalServerError)
	})

	requestLogging(next, log.New(&logs, "", 0)).ServeHTTP(
		underlying, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

	// The second write attempted six bytes but delivered only two.
	assertRequestLog(t, readRequestLog(t, logs.String()), http.MethodGet, "/artists/17", http.StatusOK, 7)
	if !reflect.DeepEqual(underlying.statuses, []int{http.StatusOK}) {
		t.Errorf("forwarded statuses = %v, want [200]", underlying.statuses)
	}
}

func TestRequestLoggingInformationalStatuses(t *testing.T) {
	for _, tt := range []struct {
		name         string
		finalStatus  int
		body         string
		wantStatus   int
		wantStatuses []int
	}{
		{name: "explicit final status", finalStatus: http.StatusAccepted, body: "accepted",
			wantStatus: http.StatusAccepted, wantStatuses: []int{100, 103, 202}},
		{name: "implicit final status", body: "ok",
			wantStatus: http.StatusOK, wantStatuses: []int{100, 103, 200}},
		{name: "only informational output",
			wantStatus: http.StatusOK, wantStatuses: []int{100, 103}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			// ResponseRecorder treats 1xx as final, so inspect forwarded calls with a spy.
			underlying := &recoveryTestWriter{}
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusContinue)
				w.WriteHeader(http.StatusEarlyHints)
				if tt.finalStatus != 0 {
					w.WriteHeader(tt.finalStatus)
				}
				if tt.body != "" {
					_, _ = w.Write([]byte(tt.body))
				}
				if tt.finalStatus != 0 || tt.body != "" {
					w.WriteHeader(http.StatusInternalServerError)
				}
			})

			requestLogging(next, log.New(&logs, "", 0)).ServeHTTP(
				underlying, httptest.NewRequest(http.MethodGet, "/artists/17", nil))

			assertRequestLog(t, readRequestLog(t, logs.String()), http.MethodGet, "/artists/17", tt.wantStatus, len(tt.body))
			if !reflect.DeepEqual(underlying.statuses, tt.wantStatuses) {
				t.Errorf("forwarded statuses = %v, want %v", underlying.statuses, tt.wantStatuses)
			}
			if got := underlying.body.String(); got != tt.body {
				t.Errorf("forwarded body = %q, want %q", got, tt.body)
			}
		})
	}
}

func TestRequestLoggingStateIsPerRequest(t *testing.T) {
	var logs bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/first":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("first"))
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("missing"))
		}
	})
	handler := requestLogging(next, log.New(&logs, "", 0))
	for _, tt := range []struct {
		path   string
		status int
		size   int
	}{
		{path: "/first", status: http.StatusCreated, size: 5},
		{path: "/empty", status: http.StatusOK, size: 0},
		{path: "/missing", status: http.StatusNotFound, size: 7},
	} {
		logs.Reset()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tt.path, nil))
		assertRequestLog(t, readRequestLog(t, logs.String()), http.MethodGet, tt.path, tt.status, tt.size)
	}
}

func TestRequestLoggingRecoveredPanics(t *testing.T) {
	const diagnostic = "private handler panic"
	for _, tt := range []struct {
		name      string
		templates *Templates
		status    int
		body      string
		want      int
	}{
		{name: "before output", templates: recoveryTestTemplates(t), want: http.StatusInternalServerError},
		{name: "plain-text fallback", templates: &Templates{}, want: http.StatusInternalServerError},
		{name: "after body", templates: recoveryTestTemplates(t), body: "partial", want: http.StatusOK},
		{name: "after explicit status", templates: recoveryTestTemplates(t), status: http.StatusNoContent, want: http.StatusNoContent},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := log.New(&logs, "", 0)
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				if tt.body != "" {
					_, _ = w.Write([]byte(tt.body))
				}
				panic(diagnostic)
			})
			// Logging surrounds recovery so it sees the final error status and body.
			handler := requestLogging(securityHeaders(recoverPanics(next, tt.templates, logger)), logger)
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/artists/17?query=PRIVATE-QUERY", nil))

			response := recorder.Result()
			defer response.Body.Close()
			assertSecurityHeaders(t, response.Header)
			if response.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.want)
			}
			body := recorder.Body.String()
			if tt.want != http.StatusInternalServerError {
				if body != tt.body {
					t.Errorf("committed body = %q, want %q", body, tt.body)
				}
			} else if tt.templates.internalError == nil {
				if body != "Internal Server Error\n" {
					t.Errorf("fallback body = %q, want plain-text error", body)
				}
			} else if !strings.Contains(body, "Something went wrong") {
				t.Error("response is missing the recovery page")
			}
			if strings.Contains(body, diagnostic) || strings.Contains(logs.String(), "PRIVATE-QUERY") {
				t.Error("response exposes panic details or logs expose the query")
			}
			lines := strings.Split(strings.TrimSuffix(logs.String(), "\n"), "\n")
			if len(lines) != 2 || !strings.Contains(lines[0], diagnostic) {
				t.Fatalf("want a panic diagnostic followed by one request log, got %q", logs.String())
			}
			assertRequestLog(t, readRequestLog(t, lines[1]+"\n"), http.MethodGet, "/artists/17", tt.want, recorder.Body.Len())
		})
	}
}
