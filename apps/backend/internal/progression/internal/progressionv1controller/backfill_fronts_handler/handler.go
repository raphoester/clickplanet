package backfill_fronts_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts/usecases/backfill_fronts_usecase"
)

func New(useCase backfill_fronts_usecase.Executor) BackfillFrontsHandler {
	return BackfillFrontsHandler{useCase: useCase}
}

type BackfillFrontsHandler struct {
	useCase backfill_fronts_usecase.Executor
}

func (h BackfillFrontsHandler) BackfillFronts(
	ctx context.Context,
	req *connect.Request[progressionv1.BackfillFrontsRequest],
) (*connect.Response[progressionv1.BackfillFrontsResponse], error) {
	backfilled, err := h.useCase.Execute(ctx, req.Msg.GetDryRun())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&progressionv1.BackfillFrontsResponse{
		Accounts: uint32(backfilled.Accounts), //nolint:gosec // counted from the stats' rows, never negative or past 2^32.
		Filled:   uint32(backfilled.Filled),   //nolint:gosec // as above.
		Skipped:  uint32(backfilled.Skipped),  //nolint:gosec // as above.
	}), nil
}
