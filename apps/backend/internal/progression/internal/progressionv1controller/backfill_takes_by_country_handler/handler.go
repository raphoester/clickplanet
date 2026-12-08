package backfill_takes_by_country_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country/usecases/backfill_takes_by_country_usecase"
)

func New(useCase backfill_takes_by_country_usecase.Executor) BackfillTakesByCountryHandler {
	return BackfillTakesByCountryHandler{useCase: useCase}
}

type BackfillTakesByCountryHandler struct {
	useCase backfill_takes_by_country_usecase.Executor
}

func (h BackfillTakesByCountryHandler) BackfillTakesByCountry(
	ctx context.Context,
	req *connect.Request[progressionv1.BackfillTakesByCountryRequest],
) (*connect.Response[progressionv1.BackfillTakesByCountryResponse], error) {
	backfilled, err := h.useCase.Execute(ctx, req.Msg.GetDryRun())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&progressionv1.BackfillTakesByCountryResponse{
		Accounts: uint32(backfilled.Accounts), //nolint:gosec // counted from the stats' rows, never negative or past 2^32.
		Filled:   uint32(backfilled.Filled),   //nolint:gosec // as above.
		Skipped:  uint32(backfilled.Skipped),  //nolint:gosec // as above.
	}), nil
}
