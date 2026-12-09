package cphttpserver_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpctx"
	"github.com/raphoester/countryclicker-backend/internal/shared/cphttpserver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggingMiddlewareKeepsTheWriterFlushable(t *testing.T) {
	var flushable bool

	middleware := cphttpserver.NewLoggingMiddleware(slog.New(slog.DiscardHandler))
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, flushable = w.(http.Flusher)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))

	require.True(t, flushable)
}

func TestLoggingMiddlewareLogsOnlyServerErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		logged bool
	}{
		{http.StatusOK, false},
		{http.StatusTooManyRequests, false},
		{http.StatusUnauthorized, false},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
	} {
		var out bytes.Buffer
		middleware := cphttpserver.NewLoggingMiddleware(slog.New(slog.NewTextHandler(&out, nil)))
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
		}))

		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/x", nil))

		require.Equal(t, tc.logged, out.Len() > 0, "status %d", tc.status)
	}
}

func TestLoggingMiddlewareSaysNothingForAnImplicitOK(t *testing.T) {
	var out bytes.Buffer
	middleware := cphttpserver.NewLoggingMiddleware(slog.New(slog.NewTextHandler(&out, nil)))
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))

	require.Zero(t, out.Len())
}

func TestIPReaderMiddleware(t *testing.T) {
	readIP := func(r *http.Request) string {
		seen := ""
		handler := cphttpserver.IPReaderMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			seen = cpctx.GetSourceIP(r.Context())
		}))
		handler.ServeHTTP(httptest.NewRecorder(), r)
		return seen
	}

	t.Run("prefers the address the reverse proxy resolved", func(t *testing.T) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/matches.v1.MatchService/Click", nil)
		r.RemoteAddr = "10.0.0.1:4242"
		r.Header.Set("X-Real-IP", "1.2.3.4")

		require.Equal(t, "1.2.3.4", readIP(r))
	})

	t.Run("falls back to the peer address, without its port", func(t *testing.T) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/matches.v1.MatchService/Click", nil)
		r.RemoteAddr = "192.168.1.7:51234"

		require.Equal(t, "192.168.1.7", readIP(r))
	})

	t.Run("keeps a peer address that carries no port", func(t *testing.T) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/matches.v1.MatchService/Click", nil)
		r.RemoteAddr = "@"

		require.Equal(t, "@", readIP(r))
	})
}

func TestCorsMiddlewareAllowsTheSessionHeader(t *testing.T) {
	handler := cphttpserver.NewCorsMiddleware(origins)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/matches.v1.MatchService/Click", nil))

	allowed := recorder.Header().Get("Access-Control-Allow-Headers")
	require.Contains(t, allowed, cpconnect.SessionHeader)
	require.Contains(t, allowed, "Content-Type")
	require.Contains(t, allowed, "Connect-Protocol-Version")
}

var origins = []string{"https://countryclicker.com", "https://countryclicker.lol"}

func TestCorsMiddlewareAnswersEachConfiguredOriginByItsName(t *testing.T) {
	handler := cphttpserver.NewCorsMiddleware(origins)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	for _, origin := range origins {
		for _, method := range []string{http.MethodOptions, http.MethodPost} {
			recorder := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), method, "/guests.v1.GuestService/CreateGuest", nil)
			req.Header.Set("Origin", origin)
			handler.ServeHTTP(recorder, req)

			assert.Equal(t, origin, recorder.Header().Get("Access-Control-Allow-Origin"), method)
			assert.Equal(t, "true", recorder.Header().Get("Access-Control-Allow-Credentials"), method)
			assert.Equal(t, "Origin", recorder.Header().Get("Vary"), method)
			assert.Equal(t, "7200", recorder.Header().Get("Access-Control-Max-Age"), method)
		}
	}
}

func TestCorsMiddlewareNamesNoOtherOrigin(t *testing.T) {
	handler := cphttpserver.NewCorsMiddleware(origins)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	recorder := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/guests.v1.GuestService/CreateGuest", nil)
	req.Header.Set("Origin", "https://clickplanet.lol")
	handler.ServeHTTP(recorder, req)

	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
}

func TestEveryResponseNamesTheBootAndThePageMayReadIt(t *testing.T) {
	handler := cphttpserver.MiddlewareStack(
		cphttpserver.NewCorsMiddleware(origins),
		cphttpserver.NewBootMiddleware("b00t"),
	)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/x", nil))

	assert.Equal(t, "b00t", recorder.Header().Get(cphttpserver.BootHeader))
	assert.Contains(t, recorder.Header().Get("Access-Control-Expose-Headers"), cphttpserver.BootHeader)
}
