package one_click_handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
)

const Path = "/promo/unsubscribe"

type UseCase interface {
	Execute(ctx context.Context, key keys.Key, on bool) error
}

// page is the address of the page a mail's Unsubscribe link opens, such as https://clickplanet.lol/emails.
func New(useCase UseCase, page string, logger *slog.Logger) http.Handler {
	return &Handler{useCase: useCase, page: page, logger: logger}
}

// The List-Unsubscribe address of every marketing mail, https://api.clickplanet.lol/promo/unsubscribe?k=<key>, with
// List-Unsubscribe-Post: List-Unsubscribe=One-Click (RFC 8058): Gmail's and Yahoo's own Unsubscribe POST it, from
// their servers, with no page and no cookie. The POST stops the mails whatever its body, and answers 200 whether or not
// the key is known, so the answer says nothing of which keys exist. A GET never unsubscribes: a mail scanner, or a
// client that opens the address, is sent to the page and its button.
type Handler struct {
	useCase UseCase
	page    string
	logger  *slog.Logger
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("k")
	switch r.Method {
	case http.MethodPost:
	case http.MethodGet, http.MethodHead:
		http.Redirect(w, r, h.page+"?"+url.Values{"k": {text}}.Encode(), http.StatusSeeOther)
		return
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key, err := keys.KeyOf(text)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	err = h.useCase.Execute(r.Context(), key, false)
	switch {
	case errors.Is(err, keys.ErrUnknownKey):
	case err != nil:
		h.logger.Error("a one-click unsubscribe was not kept", slog.Any("error", err))
		http.Error(w, "not kept, send again", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
