package set_language_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/inmemory_language_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/languages/usecases/set_language_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/playerv1controller/set_language_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const adaID = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

var monday = time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC)

func handler() (set_language_handler.SetLanguageHandler, *inmemory_language_store.Store) {
	store := inmemory_language_store.New()
	return set_language_handler.New(set_language_usecase.New(store, cptime.NewFixedClock(monday))), store
}

func signedIn(ctx context.Context) context.Context {
	return cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, adaID))
}

func setLanguage(ctx context.Context, h set_language_handler.SetLanguageHandler, tag string, picked bool) (*playerv1.Language, error) {
	res, err := h.SetLanguage(ctx, connect.NewRequest(&playerv1.SetLanguageRequest{
		Language: &playerv1.Language{Tag: tag, Picked: picked},
	}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the test reads the handler's own error.
	}
	return res.Msg.GetLanguage(), nil
}

func TestTheLanguageIsKeptForTheCallerAndAnswered(t *testing.T) {
	h, store := handler()

	kept, err := setLanguage(signedIn(t.Context()), h, "pt-BR", true)

	require.NoError(t, err)
	assert.Equal(t, "pt-BR", kept.GetTag())
	assert.True(t, kept.GetPicked())
	account, err := players.AccountIDOf(adaID)
	require.NoError(t, err)
	assert.Equal(t, languages.Snapshot{Tag: "pt-BR", Picked: true, ToldAt: monday}, store.Kept(account))
}

func TestTheAnswerIsThePickTheBrowsersLanguageLeft(t *testing.T) {
	h, _ := handler()
	_, err := setLanguage(signedIn(t.Context()), h, "fr", true)
	require.NoError(t, err)

	kept, err := setLanguage(signedIn(t.Context()), h, "en", false)

	require.NoError(t, err)
	assert.Equal(t, "fr", kept.GetTag())
	assert.True(t, kept.GetPicked())
}

func TestAGuestIsPermissionDenied(t *testing.T) {
	h, _ := handler()

	_, err := setLanguage(cpctx.AddAccountToContext(t.Context(), adaID), h, "fr", true)

	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}

func TestALanguageThePageDoesNotSpeakIsInvalidArgument(t *testing.T) {
	h, _ := handler()

	_, err := setLanguage(signedIn(t.Context()), h, "it", true)

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	h, _ := handler()

	_, err := setLanguage(t.Context(), h, "fr", true)

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
