package set_emails_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/set_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const adaID = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

var noon = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func handler() (set_emails_handler.SetEmailsHandler, *optouts.MemoryStore) {
	store := optouts.NewMemoryStore()
	return set_emails_handler.New(set_emails_usecase.New(store, cptime.NewFixedClock(noon))), store
}

func signedIn(ctx context.Context) context.Context {
	return cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, adaID))
}

func setEmails(ctx context.Context, h set_emails_handler.SetEmailsHandler, on bool) (bool, error) {
	res, err := h.SetEmails(ctx, connect.NewRequest(&promov1.SetEmailsRequest{On: on}))
	if err != nil {
		return false, err //nolint:wrapcheck // the test reads the handler's own error.
	}
	return res.Msg.GetOn(), nil
}

func TestTheCallersNoIsKeptAndItsYesForgetsIt(t *testing.T) {
	h, store := handler()
	ada, err := accounts.IDOf(adaID)
	require.NoError(t, err)

	on, err := setEmails(signedIn(t.Context()), h, false)
	require.NoError(t, err)
	assert.False(t, on)
	at, out := store.Out(ada)
	assert.True(t, out)
	assert.Equal(t, noon, at)

	on, err = setEmails(signedIn(t.Context()), h, true)
	require.NoError(t, err)
	assert.True(t, on)
	_, out = store.Out(ada)
	assert.False(t, out)
}

func TestAGuestIsPermissionDenied(t *testing.T) {
	h, _ := handler()

	_, err := setEmails(cpctx.AddAccountToContext(t.Context(), adaID), h, false)

	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	h, _ := handler()

	_, err := setEmails(t.Context(), h, false)

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
