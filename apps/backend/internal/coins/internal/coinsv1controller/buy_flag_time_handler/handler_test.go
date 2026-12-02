package buy_flag_time_handler_test

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_flag_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime/usecases/buy_flag_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/purchases"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

const (
	ada     = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"
	request = "5f0e6a3c-2b1d-4c7e-9a8f-1e2d3c4b5a69"
)

type useCase struct {
	asked []buy_flag_time_usecase.In
	err   error
}

func (u *useCase) Execute(_ context.Context, in buy_flag_time_usecase.In) (buy_flag_time_usecase.Out, error) {
	u.asked = append(u.asked, in)
	return buy_flag_time_usecase.Out{Balance: 40}, u.err
}

func buy(ctx context.Context, buying *useCase, period flagsv1.TimePeriod) (*connect.Response[coinsv1.BuyFlagTimeResponse], error) {
	return buy_flag_time_handler.New(buying).BuyFlagTime(ctx, connect.NewRequest(&coinsv1.BuyFlagTimeRequest{ //nolint:wrapcheck // the handler's answer, as the page reads it.
		RequestId: request, Period: period, Price: 960,
	}))
}

func signedIn(t *testing.T) context.Context {
	t.Helper()
	return cpctx.AddLinkedToContext(cpctx.AddAccountToContext(t.Context(), ada))
}

func TestABuyIsTheCallersInTheCoinsWords(t *testing.T) {
	buying := &useCase{}

	res, err := buy(signedIn(t), buying, flagsv1.TimePeriod_TIME_PERIOD_MONTH)

	require.NoError(t, err)
	assert.Equal(t, uint64(40), res.Msg.GetBalance())
	assert.Equal(t, []buy_flag_time_usecase.In{{
		Account: wallets.AccountID(uuid.MustParse(ada)), Request: purchases.RequestID(uuid.MustParse(request)),
		Wanted: flagtime.Offer{Period: flagtime.Month, Price: 960},
	}}, buying.asked)
}

func TestAGuestAndABadRequestBuyNothing(t *testing.T) {
	buying := &useCase{}

	_, err := buy(cpctx.AddAccountToContext(t.Context(), ada), buying, flagsv1.TimePeriod_TIME_PERIOD_MONTH)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = buy(signedIn(t), buying, flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, buying.asked)
}

func TestEachRefusalIsAFailedPrecondition(t *testing.T) {
	for _, refusal := range []error{flagtime.ErrNotOnSale, flagtime.ErrTooNew, wallets.ErrTooFew, flagtime.ErrAnother} {
		_, err := buy(signedIn(t), &useCase{err: fmt.Errorf("wrapped: %w", refusal)}, flagsv1.TimePeriod_TIME_PERIOD_MONTH)
		assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err), "%v", refusal)
	}
}
