// Command calculator-backend is the entrypoint for the calculator REST service.
//
// It wires the HTTP handlers, applies cross-cutting middleware, and runs an
// http.Server with production-sensible timeouts and graceful shutdown. All
// configuration is read from the environment so the same binary runs unchanged
// locally and in a container.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"calculator-backend/internal/api"
)

func main() {
	// Structured JSON logging to stdout is the twelve-factor convention: the
	// container runtime is responsible for collecting the stream.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	port := getEnv("PORT", "8080")
	allowedOrigin := getEnv("CORS_ALLOWED_ORIGIN", "*")

	// Build the router and wrap it with middleware. Order matters: Recover is
	// outermost so it can catch panics from everything inside; CORS is
	// innermost so its headers are present on every response, errors included.
	handler := api.NewHandler()
	root := api.Chain(handler.Routes(),
		api.Recover(logger),
		api.Logging(logger),
		api.CORS(allowedOrigin),
	)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: root,
		// Timeouts guard against slow-client resource exhaustion (Slowloris).
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Run ListenAndServe in a goroutine so main can block waiting for a
	// shutdown signal instead of on the server itself.
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", srv.Addr, "cors_origin", allowedOrigin)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Block until we either fail to start or receive an interrupt/termination
	// signal (Ctrl+C locally, SIGTERM from the container runtime).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		logger.Error("server failed to start", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("shutdown signal received; draining in-flight requests")
	}

	// Graceful shutdown: stop accepting new connections and give in-flight
	// requests up to 10s to finish before forcing the process down.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}

// getEnv returns the value of the environment variable key, or fallback when
// it is unset or empty.
func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
