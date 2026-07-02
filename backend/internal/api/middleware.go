package api

import (
	"log/slog"
	"net/http"
	"time"
)

// Middleware is the standard Go decorator signature: it wraps an http.Handler
// and returns a new one. Composing behaviour this way keeps cross-cutting
// concerns (CORS, logging, panic recovery) out of the business handlers.
type Middleware func(http.Handler) http.Handler

// Chain applies middlewares so that the first argument is the OUTERMOST layer.
// e.g. Chain(h, Recover, Logging, CORS) yields Recover(Logging(CORS(h))), so a
// request flows Recover → Logging → CORS → handler.
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// CORS adds cross-origin headers and short-circuits preflight (OPTIONS)
// requests with 204. allowedOrigin of "*" permits any origin, which is
// convenient for a demo/assignment and for `curl`; lock this to the real
// frontend origin in production.
//
// Note: in the Docker Compose topology the browser talks to nginx, which
// reverse-proxies /api to this service on the same origin, so CORS is not even
// exercised there — it exists to support the Vite dev server and direct API
// consumers.
func CORS(allowedOrigin string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// statusRecorder wraps ResponseWriter to capture the status code so the logging
// middleware can report it. It defaults to 200, the status net/http implicitly
// sends if a handler writes a body without calling WriteHeader.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Logging emits one structured line per request (method, path, status,
// latency). Structured logs (slog) are trivially parseable by log aggregators.
func Logging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			logger.Info("http_request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", float64(time.Since(start).Microseconds())/1000.0,
			)
		})
	}
}

// Recover converts a panic in any downstream handler into a clean 500 instead
// of a dropped connection, and logs it. This keeps a single bad request from
// taking down the process.
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic_recovered", "error", rec, "path", r.URL.Path)
					writeError(w, http.StatusInternalServerError, "internal_error",
						"An unexpected internal error occurred")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
