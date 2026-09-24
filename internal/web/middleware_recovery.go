package web

import (
	"log"
	"net/http"
)

type recoveryResponseWriter struct {
	http.ResponseWriter
	committed bool
}

func recoverPanics(next http.Handler, templates *Templates, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			panicValue := recover()

			if panicValue != nil {
				logger.Printf("request panic: %v", panicValue)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
