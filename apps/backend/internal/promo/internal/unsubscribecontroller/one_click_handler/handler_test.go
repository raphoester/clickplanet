package one_click_handler_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_by_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/unsubscribecontroller/one_click_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ada = keys.AccountID{15: 1}

const (
	adas = "0123456789abcdef0123456789abcdef"
	page = "https://clickplanet.lol/emails"
)

func handler() (http.Handler, *optouts.MemoryStore) {
	held, out := keys.NewMemoryStore(), optouts.NewMemoryStore()
	held.Keep(ada, adas)
	useCase := set_emails_by_key_usecase.New(held, out, cptime.NewFixedClock(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)))
	return one_click_handler.New(useCase, page, slog.New(slog.DiscardHandler)), out
}

func serve(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func TestTheMailboxsOneClickPOSTStopsTheMails(t *testing.T) {
	h, out := handler()

	res := serve(t, h, http.MethodPost, one_click_handler.Path+"?k="+adas, "List-Unsubscribe=One-Click")

	assert.Equal(t, http.StatusOK, res.Code)
	_, stopped := out.Out(ada)
	assert.True(t, stopped)
}

func TestThePOSTStopsTheMailsWhateverItsBodyAndTwiceIsOnce(t *testing.T) {
	for _, body := range []string{"", "something else", "List-Unsubscribe=One-Click"} {
		h, out := handler()

		assert.Equal(t, http.StatusOK, serve(t, h, http.MethodPost, one_click_handler.Path+"?k="+adas, body).Code, body)
		assert.Equal(t, http.StatusOK, serve(t, h, http.MethodPost, one_click_handler.Path+"?k="+adas, body).Code, body)

		_, stopped := out.Out(ada)
		assert.True(t, stopped, body)
	}
}

func TestAKeyNotKnownOrNotAKeyIsAnswered200AndChangesNothing(t *testing.T) {
	for _, target := range []string{
		one_click_handler.Path + "?k=ffffffffffffffffffffffffffffffff",
		one_click_handler.Path + "?k=not-a-key",
		one_click_handler.Path,
	} {
		h, out := handler()

		res := serve(t, h, http.MethodPost, target, "List-Unsubscribe=One-Click")

		assert.Equal(t, http.StatusOK, res.Code, target)
		_, stopped := out.Out(ada)
		assert.False(t, stopped, target)
	}
}

func TestAGETNeverUnsubscribesAndOpensThePageWithItsButton(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		h, out := handler()

		res := serve(t, h, method, one_click_handler.Path+"?k="+adas, "")

		assert.Equal(t, http.StatusSeeOther, res.Code, method)
		assert.Equal(t, page+"?k="+adas, res.Header().Get("Location"), method)
		_, stopped := out.Out(ada)
		assert.False(t, stopped, method)
	}
}

func TestTheKeyIsEscapedInTheRedirect(t *testing.T) {
	h, _ := handler()

	res := serve(t, h, http.MethodGet, one_click_handler.Path+"?k=%3Cscript%3E%26x%3D1", "")

	assert.Equal(t, page+"?k=%3Cscript%3E%26x%3D1", res.Header().Get("Location"))
}

func TestAnotherMethodIsRefused(t *testing.T) {
	h, out := handler()

	res := serve(t, h, http.MethodDelete, one_click_handler.Path+"?k="+adas, "")

	assert.Equal(t, http.StatusMethodNotAllowed, res.Code)
	_, stopped := out.Out(ada)
	assert.False(t, stopped)
}

type failing struct{}

func (failing) Execute(context.Context, keys.Key, bool) error {
	return errors.New("the database is down")
}

func TestAStopThatWasNotKeptIsAnswered500SoTheMailboxMayTryAgain(t *testing.T) {
	res := serve(t, one_click_handler.New(failing{}, page, slog.New(slog.DiscardHandler)), http.MethodPost,
		one_click_handler.Path+"?k="+adas, "List-Unsubscribe=One-Click")

	require.Equal(t, http.StatusInternalServerError, res.Code)
}
