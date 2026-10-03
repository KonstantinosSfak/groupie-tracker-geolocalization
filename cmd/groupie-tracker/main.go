package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"groupie-tracker/internal/groupie"
	"groupie-tracker/internal/web"
)

const (
	apiBaseURL      = "https://groupietrackers.herokuapp.com/api"
	clientTimeout   = 10 * time.Second // per API request
	startupTimeout  = 15 * time.Second // whole catalogue load
	shutdownTimeout = 10 * time.Second // in-flight requests on Ctrl-C
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run returns startup errors to main, which may terminate; once the server is
// listening, request errors are handled by the handlers and never stop it.
func run() error {
	logger := log.New(os.Stderr, "", log.LstdFlags)

	templates, err := web.LoadTemplates("web/templates")
	if err != nil {
		return err
	}

	// ctx is canceled on Ctrl-C or SIGTERM, during startup or while serving.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	catalogue, err := groupie.LoadCatalogue(startupCtx, &http.Client{Timeout: clientTimeout}, apiBaseURL)
	cancelStartup()
	if err != nil {
		return fmt.Errorf("load catalogue: %w", err)
	}

	handler, err := web.NewHandler(templates, catalogue, "web/static", logger)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ErrorLog:          logger,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.ListenAndServe()
	}()
	logger.Printf("Groupie Tracker listening on http://localhost%s", server.Addr)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	logger.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
