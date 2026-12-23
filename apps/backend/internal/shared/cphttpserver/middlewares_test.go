package cphttpserver_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cphttpserver"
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

func TestStripSessionCookies(t *testing.T) {
	const cookies = "cp_sid=private; cp_admin=also-private"
	for _, tc := range []struct {
		path, token, wantCookie string
	}{
		{"/auth.v1.AuthService/ResumeSession", "", cookies},
		{"/auth.v1.AuthService/CreateSession", "", cookies},
		{"/auth.v1.AuthService/StartSignIn", "click", cookies},
		{"/auth.v1.AuthService/CompleteSignIn", "click", cookies},
		{"/auth.v1.AuthService/CreateSession", "expired", cookies},
		{"/auth.v1.AuthService/ResumeSession", "expired", cookies},
		{"/auth.v1.AuthServiceOther/GetProfile", "click", ""},
		{"/planet.v1.ClickService/GetAllegiance", "expired", ""},
		{"/chat.v1.ChatService/ListenForEvents", "identity", ""},
		{"/planet.v1.ClickService/Click", "click", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, nil)
			req.Header.Set("Cookie", cookies)
			if tc.token != "" {
				req.Header.Set(cpconnect.SessionHeader, tc.token)
			}
			handler := cphttpserver.StripSessionCookies(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.wantCookie, r.Header.Get("Cookie"))
				assert.Equal(t, tc.token, r.Header.Get(cpconnect.SessionHeader))
			}))
			handler.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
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
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/planet.v1.ClickService/Click", nil)
		r.RemoteAddr = "10.0.0.1:4242"
		r.Header.Set("X-Real-IP", "1.2.3.4")

		require.Equal(t, "1.2.3.4", readIP(r))
	})

	t.Run("falls back to the peer address, without its port", func(t *testing.T) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/planet.v1.ClickService/Click", nil)
		r.RemoteAddr = "192.168.1.7:51234"

		require.Equal(t, "192.168.1.7", readIP(r))
	})

	t.Run("keeps a peer address that carries no port", func(t *testing.T) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/planet.v1.ClickService/Click", nil)
		r.RemoteAddr = "@"

		require.Equal(t, "@", readIP(r))
	})
}

func TestCorsMiddlewareAllowsTheSessionHeader(t *testing.T) {
	handler := cphttpserver.NewCorsMiddleware("https://clickplanet.lol")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/planet.v1.ClickService/Click", nil))

	allowed := recorder.Header().Get("Access-Control-Allow-Headers")
	require.Contains(t, allowed, cpconnect.SessionHeader)
	require.Contains(t, allowed, "Content-Type")
	require.Contains(t, allowed, "Connect-Protocol-Version")
}

func TestCorsMiddlewareAllowsCredentialsFromTheConfiguredOrigin(t *testing.T) {
	handler := cphttpserver.NewCorsMiddleware("https://clickplanet.lol")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	for _, method := range []string{http.MethodOptions, http.MethodPost} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, "/auth.v1.AuthService/CreateSession", nil))

		assert.Equal(t, "https://clickplanet.lol", recorder.Header().Get("Access-Control-Allow-Origin"), method)
		assert.Equal(t, "true", recorder.Header().Get("Access-Control-Allow-Credentials"), method)
		assert.Equal(t, "Origin", recorder.Header().Get("Vary"), method)
	}
}

func TestEveryResponseNamesTheBootAndThePageMayReadIt(t *testing.T) {
	handler := cphttpserver.MiddlewareStack(
		cphttpserver.NewCorsMiddleware("https://clickplanet.lol"),
		cphttpserver.NewBootMiddleware("b00t"),
	)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/x", nil))

	assert.Equal(t, "b00t", recorder.Header().Get(cphttpserver.BootHeader))
	assert.Contains(t, recorder.Header().Get("Access-Control-Expose-Headers"), cphttpserver.BootHeader)
}
