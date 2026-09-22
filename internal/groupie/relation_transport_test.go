package groupie

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchRelationsMalformedURL(t *testing.T) {
	called := false
	client := &http.Client{Transport: relationRoundTripFunc(func(*http.Request) (*http.Response, error) {
		called = true
		return nil, errors.New("unexpected transport call")
	})}

	_, err := fetchRelations(context.Background(), client, "://invalid")
	if err == nil {
		t.Fatal("expected an error for a malformed base URL")
	}
	if called {
		t.Fatal("malformed URL reached the HTTP transport")
	}
}

func TestFetchRelationsTransportFailure(t *testing.T) {
	wantErr := errors.New("relation transport failed")
	client := &http.Client{Transport: relationRoundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, wantErr
	})}

	_, err := fetchRelations(context.Background(), client, "http://relation.test")
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want original transport error %v", err, wantErr)
	}
}

func TestFetchRelationsContextCancellation(t *testing.T) {
	server, started := relationBlockedServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, err := fetchRelations(ctx, server.Client(), server.URL)
		result <- err
	}()

	// Cancel only after the request reaches the server, so this checks an
	// in-flight request rather than a context canceled before the request.
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("request did not reach the local server")
	}
	cancel()

	if err := relationAwaitFetchError(t, result); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context cancellation", err)
	}
}

func TestFetchRelationsContextDeadline(t *testing.T) {
	server, _ := relationBlockedServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, err := fetchRelations(ctx, server.Client(), server.URL)
		result <- err
	}()

	if err := relationAwaitFetchError(t, result); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got error %v, want context deadline exceeded", err)
	}
}

func TestFetchRelationsClientTimeout(t *testing.T) {
	server, _ := relationBlockedServer(t)
	client := server.Client()
	client.Timeout = 100 * time.Millisecond

	result := make(chan error, 1)
	go func() {
		_, err := fetchRelations(context.Background(), client, server.URL)
		result <- err
	}()

	err := relationAwaitFetchError(t, result)
	var timeoutErr net.Error
	if !errors.As(err, &timeoutErr) || !timeoutErr.Timeout() {
		t.Fatalf("got error %v, want an HTTP client timeout", err)
	}
}

func TestFetchRelationsClosesResponseBody(t *testing.T) {
	const validJSON = `{"index":[{"id":1,"datesLocations":{}}]}`
	readErr := errors.New("relation body read failed")

	tests := []struct {
		name   string
		status int
		reader io.Reader
		fail   bool
		cause  error
	}{
		{
			name:   "success",
			status: http.StatusOK,
			reader: strings.NewReader(validJSON),
		},
		{
			name:   "non_success_status",
			status: http.StatusServiceUnavailable,
			reader: strings.NewReader(validJSON),
			fail:   true,
		},
		{
			name:   "JSON_failure",
			status: http.StatusOK,
			reader: strings.NewReader(`{"index":`),
			fail:   true,
		},
		{
			name:   "read_failure",
			status: http.StatusOK,
			reader: relationErrorReader{err: readErr},
			fail:   true,
			cause:  readErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := &relationTrackedBody{Reader: tt.reader}
			client := &http.Client{Transport: relationRoundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tt.status, Body: body}, nil
			})}

			_, err := fetchRelations(context.Background(), client, "http://relation.test")
			if (err != nil) != tt.fail {
				t.Errorf("got error %v, want error: %t", err, tt.fail)
			}
			if tt.cause != nil && !errors.Is(err, tt.cause) {
				t.Errorf("got error %v, want original body read error %v", err, tt.cause)
			}
			if !body.closed {
				t.Error("response body was not closed")
			}
		})
	}
}

type relationRoundTripFunc func(*http.Request) (*http.Response, error)

func (f relationRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type relationTrackedBody struct {
	io.Reader
	closed bool
}

func (body *relationTrackedBody) Close() error {
	body.closed = true
	return nil
}

type relationErrorReader struct {
	err error
}

func (reader relationErrorReader) Read([]byte) (int, error) {
	return 0, reader.err
}

// The release channel also ends the handler if a broken implementation ignores
// cancellation. Cleanup releases it before shutting down the test server.
func relationBlockedServer(t *testing.T) (*httptest.Server, <-chan struct{}) {
	t.Helper()
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	return server, started
}

func relationAwaitFetchError(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("fetchRelations did not finish after cancellation or timeout")
		return nil
	}
}
