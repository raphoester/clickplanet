package get_emails_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

const adaID = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type query map[accounts.AccountID]bool

func (q query) EmailsOn(_ context.Context, account accounts.AccountID) (bool, error) {
	out := q[account]
	return !out, nil
}

func signedIn(ctx context.Context) context.Context {
	return cpctx.AddLinkedToContext(cpctx.AddAccountToContext(ctx, adaID))
}

func getEmails(ctx context.Context, out query) (*promov1.GetEmailsResponse, error) {
	res, err := get_emails_handler.New(out).GetEmails(ctx, connect.NewRequest(&promov1.GetEmailsRequest{}))
	if err != nil {
		return nil, err //nolint:wrapcheck // the test reads the handler's own error.
	}
	return res.Msg, nil
}

func TestASignedInCallerReadsItsOwnYesOrNo(t *testing.T) {
	ada, err := accounts.IDOf(adaID)
	require.NoError(t, err)

	on, err := getEmails(signedIn(t.Context()), query{})
	require.NoError(t, err)
	assert.True(t, on.GetOn(), "no row means in")

	off, err := getEmails(signedIn(t.Context()), query{ada: true})
	require.NoError(t, err)
	assert.False(t, off.GetOn())
}

func TestAGuestIsPermissionDenied(t *testing.T) {
	_, err := getEmails(cpctx.AddAccountToContext(t.Context(), adaID), query{})

	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	_, err := getEmails(t.Context(), query{})

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}
