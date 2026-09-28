package web

import (
	"log"
	"net/http"
	"time"
)

type loggingResponseWriter struct {
	http.ResponseWriter
	status       int
	bytesWritten int
}

func (w *loggingResponseWriter) WriteHeader(statusCode int) {
	if w.status != 0 {
		return
	}
	w.ResponseWriter.WriteHeader(statusCode)

	if statusCode >= 200 {
		w.status = statusCode
	}
}

func (w *loggingResponseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	counter, err := w.ResponseWriter.Write(body)

	w.bytesWritten += counter

	return counter, err
}

func requestLogging(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trackedWriter := &loggingResponseWriter{ResponseWriter: w}

		started := time.Now()

		next.ServeHTTP(trackedWriter, r)

		elapsedTime := time.Since(started)

		status := trackedWriter.status
		if status == 0 {
			status = http.StatusOK
		}

		logger.Printf(
			"method=%q path=%q status=%d bytesWritten=%d elapsedTime=%s",
			r.Method,
			r.URL.Path,
			status,
			trackedWriter.bytesWritten,
			elapsedTime,
		)
	})
}
