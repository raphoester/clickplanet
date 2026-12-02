package adjust_coins_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/adjust_coins_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets/usecases/adjust_coins_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type spy struct {
	asked []adjust_coins_usecase.In
	err   error
}

func (s *spy) Execute(_ context.Context, in adjust_coins_usecase.In) (adjust_coins_usecase.Out, error) {
	s.asked = append(s.asked, in)
	return adjust_coins_usecase.Out{Before: 10, After: 15}, s.err
}

const account = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

func TestAGrantIsMadeByTheOperatorTheGateLetIn(t *testing.T) {
	useCase := &spy{}
	operator := wallets.AccountID(uuid.MustParse("9a1d2c3b-4e5f-4a6b-8c7d-0e1f2a3b4c5d"))
	ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(operator, "Claude"))

	res, err := adjust_coins_handler.New(useCase).GrantCoins(ctx, connect.NewRequest(&coinsv1.GrantCoinsRequest{
		AccountId: account, Coins: 5, Reason: "a bug", DryRun: true,
	}))
	require.NoError(t, err)

	assert.Equal(t, uint64(15), res.Msg.GetAfter())
	assert.Equal(t, []adjust_coins_usecase.In{{
		Account: wallets.AccountID(uuid.MustParse(account)), Direction: adjust_coins_usecase.Grant, Coins: 5, Reason: "a bug",
		DryRun: true, By: wallets.Operator{Account: operator, Client: "Claude"},
	}}, useCase.asked)
}

func TestATakeOfMoreThanHeldIsAFailedPrecondition(t *testing.T) {
	_, err := adjust_coins_handler.New(&spy{err: wallets.ErrTooFew}).TakeCoins(t.Context(), connect.NewRequest(&coinsv1.TakeCoinsRequest{
		AccountId: account, Coins: 5, Reason: "a bug",
	}))

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
}

func TestNoReasonOrNoAccountIsAnInvalidArgument(t *testing.T) {
	_, err := adjust_coins_handler.New(&spy{err: wallets.ErrNoReason}).GrantCoins(t.Context(), connect.NewRequest(&coinsv1.GrantCoinsRequest{
		AccountId: account, Coins: 5,
	}))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))

	_, err = adjust_coins_handler.New(&spy{}).GrantCoins(t.Context(), connect.NewRequest(&coinsv1.GrantCoinsRequest{Coins: 5, Reason: "why"}))
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
