package grant_season_top_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/progressionmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles/usecases/grant_season_top_usecase"
)

func New(useCase grant_season_top_usecase.Executor) GrantSeasonTopHandler {
	return GrantSeasonTopHandler{useCase: useCase}
}

type GrantSeasonTopHandler struct {
	useCase grant_season_top_usecase.Executor
}

func (h GrantSeasonTopHandler) GrantSeasonTop(
	ctx context.Context,
	req *connect.Request[progressionv1.GrantSeasonTopRequest],
) (*connect.Response[progressionv1.GrantSeasonTopResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	granted, err := h.useCase.Execute(ctx, grant_season_top_usecase.In{
		Season: finales.Season(req.Msg.GetSeason()), Place: req.Msg.GetPlace(), Account: account, DryRun: req.Msg.GetDryRun(),
	})
	switch {
	case errors.Is(err, titles.ErrNoTopPlace):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, grant_season_top_usecase.ErrNotAPlayer):
		return nil, connect.NewError(connect.CodeFailedPrecondition, grant_season_top_usecase.ErrNotAPlayer)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}

	return connect.NewResponse(&progressionv1.GrantSeasonTopResponse{
		Title: progressionmessage.Title(granted.Title), Granted: granted.Granted,
	}), nil
}
