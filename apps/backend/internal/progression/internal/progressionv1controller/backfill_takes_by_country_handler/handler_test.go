package backfill_takes_by_country_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_takes_by_country_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
)

type stubUseCase struct {
	backfilled backfill_takes_by_country_usecase.Backfilled
	dryRuns    *[]bool
}

func (s stubUseCase) Execute(_ context.Context, dryRun bool) (backfill_takes_by_country_usecase.Backfilled, error) {
	*s.dryRuns = append(*s.dryRuns, dryRun)
	return s.backfilled, nil
}

func TestTheAnswerSaysHowManyAccountsWereReadFilledAndSkipped(t *testing.T) {
	dryRuns := []bool{}
	handler := backfill_takes_by_country_handler.New(stubUseCase{
		backfilled: backfill_takes_by_country_usecase.Backfilled{Accounts: 1200, Filled: 1190, Skipped: 3}, dryRuns: &dryRuns,
	})

	res, err := handler.BackfillTakesByCountry(t.Context(), connect.NewRequest(&progressionv1.BackfillTakesByCountryRequest{DryRun: true}))
	require.NoError(t, err)
	assert.Equal(t, uint32(1200), res.Msg.GetAccounts())
	assert.Equal(t, uint32(1190), res.Msg.GetFilled())
	assert.Equal(t, uint32(3), res.Msg.GetSkipped())

	_, err = handler.BackfillTakesByCountry(t.Context(), connect.NewRequest(&progressionv1.BackfillTakesByCountryRequest{}))
	require.NoError(t, err)
	assert.Equal(t, []bool{true, false}, dryRuns, "the dry run is the caller's")
}
