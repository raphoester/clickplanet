package cphttpserver

import (
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpctx"
)

func MiddlewareStack(middlewares ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(handler http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			handler = middlewares[i](handler)
		}
		return handler
	}
}

var allowedHeaders = strings.Join([]string{
	"Content-Type",
	"Connect-Protocol-Version",
	"Connect-Timeout-Ms",
	cpconnect.SessionHeader,
}, ", ")

// BootHeader names this run of the process: a page that sees it change reloads.
const BootHeader = "X-Server-Boot"

func NewBootMiddleware(boot string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(BootHeader, boot)
			next.ServeHTTP(w, r)
		})
	}
}

// preflightMaxAge is how long a browser keeps a preflight's answer: Chrome's most, two hours. With none it keeps it five
// seconds, and the first click after a pause then waits for a preflight while the next goes at once and lands first.
const preflightMaxAge = "7200"

// NewCorsMiddleware answers the origins it is given, each by its own name: the game has two domains and one API host.
func NewCorsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin := r.Header.Get("Origin"); slices.Contains(allowedOrigins, origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", BootHeader)
			w.Header().Set("Access-Control-Max-Age", preflightMaxAge)
			w.Header().Add("Vary", "Origin")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IPReaderMiddleware puts the caller's address in the context: Caddy's X-Real-IP, which it sets over any the client
// sent, else the connection's.
func IPReaderMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.Header.Get("X-Real-IP")
		if ip == "" {
			ip = remoteIP(r)
		}

		ctx := cpctx.AddIPToContext(r.Context(), ip)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func NewLoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			wrapped := &wrappedWriter{ResponseWriter: w}
			next.ServeHTTP(wrapped, r)
			if wrapped.code < http.StatusInternalServerError {
				return
			}
			logger.Warn(
				"request failed on web server",
				slog.String("method", r.Method),
				slog.String("uri", r.RequestURI),
				slog.Int("status_code", wrapped.code),
			)
		})
	}
}

type wrappedWriter struct {
	code int
	http.ResponseWriter
}

func (w *wrappedWriter) WriteHeader(statusCode int) {
	w.code = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

// Connect streams only through an http.Flusher: without this, no frames are sent.
func (w *wrappedWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}
