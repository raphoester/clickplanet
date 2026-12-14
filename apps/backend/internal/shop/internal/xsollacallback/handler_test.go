package xsollacallback

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type receiver func([]byte, string) error

func (f receiver) ReceiveXsolla(_ context.Context, raw []byte, authorization string) (wallet.XsollaNotice, error) {
	return wallet.XsollaNotice{}, f(raw, authorization)
}

func TestHandlerPassesTheExactBytesAndRefusesAnOversizedBody(t *testing.T) {
	const body = "{ \n }"
	calls := 0
	h := New(receiver(func(raw []byte, authorization string) error {
		calls++
		assert.Equal(t, body, string(raw))
		assert.Equal(t, "Signature abc", authorization)
		return nil
	}), int64(len(body)))

	assert.Equal(t, http.StatusNoContent, serve(t, h, body).Code)
	assert.Equal(t, http.StatusBadRequest, serve(t, h, body+" ").Code)
	assert.Equal(t, 1, calls)
}

func TestHandlerAnswersWithXsollasCodes(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		code int
		body string
	}{
		"signature": {wallet.ErrSignature, http.StatusBadRequest, `{"error":{"code":"INVALID_SIGNATURE","message":"Invalid signature"}}`},
		"user":      {wallet.ErrUnknown, http.StatusBadRequest, `{"error":{"code":"INVALID_USER","message":"Invalid user"}}`},
		"invalid":   {wallet.ErrInvalid, http.StatusBadRequest, `{"error":{"code":"INVALID_PARAMETER","message":"Invalid parameter"}}`},
		"mismatch":  {wallet.ErrMismatch, http.StatusBadRequest, `{"error":{"code":"INVALID_PARAMETER","message":"Invalid parameter"}}`},
		"ours":      {errors.New("database down"), http.StatusInternalServerError, ""},
		"switch":    {wallet.ErrUnavailable, http.StatusInternalServerError, ""},
	} {
		t.Run(name, func(t *testing.T) {
			h := New(receiver(func([]byte, string) error { return fmt.Errorf("private detail: %w", tc.err) }), 1024)

			w := serve(t, h, "{}")

			require.Equal(t, tc.code, w.Code)
			assert.NotContains(t, w.Body.String(), "private")
			if tc.body != "" {
				assert.JSONEq(t, tc.body, w.Body.String())
			}
		})
	}
}

func serve(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, Path, strings.NewReader(body))
	r.Header.Set("Authorization", "Signature abc")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
