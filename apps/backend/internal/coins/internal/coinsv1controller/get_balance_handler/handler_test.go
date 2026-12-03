package get_balance_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type balances map[wallets.AccountID]uint64

func (b balances) Balance(_ context.Context, account wallets.AccountID) (*coinsv1.GetBalanceResponse, error) {
	return &coinsv1.GetBalanceResponse{Balance: b[account]}, nil
}

type played map[wallets.AccountID]uint64

func (p played) DaysPlayed(_ context.Context, account wallets.AccountID) (uint64, error) {
	return p[account], nil
}

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func TestTheCallerReadsItsOwnCoins(t *testing.T) {
	id, err := wallets.AccountIDOf(account)
	require.NoError(t, err)
	ctx := cpctx.AddAccountToContext(t.Context(), account)

	res, err := get_balance_handler.New(balances{id: 76}, played{id: 9}).
		GetBalance(ctx, connect.NewRequest(&coinsv1.GetBalanceRequest{}))
	require.NoError(t, err)

	assert.Equal(t, uint64(76), res.Msg.GetBalance())
	assert.Equal(t, uint64(9), res.Msg.GetDaysPlayed(), "as progression counts them")
}

func TestACallerWithNoAccountIsUnauthenticated(t *testing.T) {
	_, err := get_balance_handler.New(balances{}, played{}).GetBalance(t.Context(), connect.NewRequest(&coinsv1.GetBalanceRequest{}))

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	require.ErrorIs(t, err, caller.ErrNoAccount)
}
