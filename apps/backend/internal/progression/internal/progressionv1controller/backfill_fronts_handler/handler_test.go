package backfill_fronts_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/backfill_fronts_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/backfill_fronts_handler"
)

type stubUseCase struct {
	backfilled backfill_fronts_usecase.Backfilled
	dryRuns    *[]bool
}

func (s stubUseCase) Execute(_ context.Context, dryRun bool) (backfill_fronts_usecase.Backfilled, error) {
	*s.dryRuns = append(*s.dryRuns, dryRun)
	return s.backfilled, nil
}

func TestTheAnswerSaysHowManyAccountsWereReadFilledAndSkipped(t *testing.T) {
	dryRuns := []bool{}
	handler := backfill_fronts_handler.New(stubUseCase{
		backfilled: backfill_fronts_usecase.Backfilled{Accounts: 1200, Filled: 1190, Skipped: 3}, dryRuns: &dryRuns,
	})

	res, err := handler.BackfillFronts(t.Context(), connect.NewRequest(&progressionv1.BackfillFrontsRequest{DryRun: true}))
	require.NoError(t, err)
	assert.Equal(t, uint32(1200), res.Msg.GetAccounts())
	assert.Equal(t, uint32(1190), res.Msg.GetFilled())
	assert.Equal(t, uint32(3), res.Msg.GetSkipped())

	_, err = handler.BackfillFronts(t.Context(), connect.NewRequest(&progressionv1.BackfillFrontsRequest{}))
	require.NoError(t, err)
	assert.Equal(t, []bool{true, false}, dryRuns, "the dry run is the caller's")
}
