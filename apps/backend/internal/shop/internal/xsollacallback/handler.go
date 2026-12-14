package xsollacallback

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

const Path = "/xsolla/webhook"

type Receiver interface {
	ReceiveXsolla(context.Context, []byte, string) (wallet.XsollaNotice, error)
}

type Handler struct {
	receiver Receiver
	maxBytes int64
}

func New(receiver Receiver, maxBytes int64) *Handler {
	return &Handler{receiver: receiver, maxBytes: maxBytes}
}

// Xsolla reads a 4xx as final and retries a 5xx for about 12 hours. Only a fault on our side asks it to retry.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.maxBytes))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	_, err = h.receiver.ReceiveXsolla(r.Context(), raw, r.Header.Get("Authorization"))
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, wallet.ErrSignature):
		refuse(w, "INVALID_SIGNATURE", "Invalid signature")
	case errors.Is(err, wallet.ErrUnknown):
		refuse(w, "INVALID_USER", "Invalid user")
	case errors.Is(err, wallet.ErrInvalid), errors.Is(err, wallet.ErrMismatch):
		refuse(w, "INVALID_PARAMETER", "Invalid parameter")
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func refuse(w http.ResponseWriter, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = io.WriteString(w, `{"error":{"code":"`+code+`","message":"`+message+`"}}`)
}
