package web

import (
	"log"
	"net/http"
)

type recoveryResponseWriter struct {
	http.ResponseWriter
	committed bool
}

func (w *recoveryResponseWriter) WriteHeader(statusCode int) {
	if w.committed {
		return
	}
	w.ResponseWriter.WriteHeader(statusCode)

	if statusCode >= 200 {
		w.committed = true
	}
}

func (w *recoveryResponseWriter) Write(body []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func recoverPanics(next http.Handler, templates *Templates, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		trackedWriter := &recoveryResponseWriter{ResponseWriter: w}

		defer func() {
			panicValue := recover()

			if panicValue != nil {
				logger.Printf("request panic: %v", panicValue)
				if !trackedWriter.committed {
					renderInternalError(trackedWriter, templates.internalError)
				}
			}

		}()
		next.ServeHTTP(trackedWriter, r)
	})
}
