package buy_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases/usecases/buy_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

const (
	ada     = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	request = "5f0e6a3c-2b1d-4c7e-9a8f-1e2d3c4b5a69"
)

type useCase struct {
	asked []buy_usecase.In
	err   error
}

func (u *useCase) Execute(_ context.Context, in buy_usecase.In) (buy_usecase.Out, error) {
	u.asked = append(u.asked, in)
	return buy_usecase.Out{Balance: 20}, u.err
}

func signedIn(t *testing.T) context.Context {
	t.Helper()

	return cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), ada))
}

func buy(ctx context.Context, buying *useCase, kind planetv1.BonusKind) (*connect.Response[coinsv1.BuyResponse], error) {
	return buy_handler.New(buying).Buy(ctx, connect.NewRequest(&coinsv1.BuyRequest{ //nolint:wrapcheck // the handler's answer, as the page reads it.
		RequestId: request, Offer: &coinsv1.Offer{
			Item: &coinsv1.Offer_Charges{Charges: &coinsv1.Charges{Kind: kind, Quantity: 2}}, Price: 100,
		},
	}))
}

func TestABuyIsTheCallersInTheCoinsWords(t *testing.T) {
	buying := &useCase{}

	res, err := buy(signedIn(t), buying, planetv1.BonusKind_BONUS_KIND_MINE)
	require.NoError(t, err)

	assert.Equal(t, uint64(20), res.Msg.GetBalance())
	assert.Equal(t, []buy_usecase.In{{
		Account: wallets.AccountID(uuid.MustParse(ada)), Request: purchases.RequestID(uuid.MustParse(request)),
		Wanted: offers.Offer{Item: "mine", Quantity: 2, Price: 100},
	}}, buying.asked)
}

func TestAGuestOrNoSessionBuysNothing(t *testing.T) {
	buying := &useCase{}

	_, err := buy(cpctx.AddAccountToContext(t.Context(), ada), buying, planetv1.BonusKind_BONUS_KIND_MINE)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = buy(t.Context(), buying, planetv1.BonusKind_BONUS_KIND_MINE)
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = buy(signedIn(t), buying, planetv1.BonusKind_BONUS_KIND_UNSPECIFIED)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, buying.asked)
}

func TestARefusedBuyIsAFailedPrecondition(t *testing.T) {
	for _, refusal := range []error{offers.ErrNotOnSale, offers.ErrLocked, wallets.ErrTooFew, purchases.ErrAnother, purchases.ErrNotNextLevel} {
		_, err := buy(signedIn(t), &useCase{err: refusal}, planetv1.BonusKind_BONUS_KIND_MINE)

		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err), "%v", refusal)
	}
}
