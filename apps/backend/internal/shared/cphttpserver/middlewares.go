package cphttpserver

import (
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1/authv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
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

func NewCorsMiddleware(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", BootHeader)
			w.Header().Add("Vary", "Origin")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// The game sends cookies to reuse the connection that minted the token. Keep them out of game handlers.
// Auth itself needs the account and sign-in cookies even if the caller also sends a session token.
func StripSessionCookies(next http.Handler) http.Handler {
	const authPath = "/" + authv1connect.AuthServiceName + "/"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(cpconnect.SessionHeader) != "" && !strings.HasPrefix(r.URL.Path, authPath) {
			r.Header.Del("Cookie")
		}
		next.ServeHTTP(w, r)
	})
}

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
