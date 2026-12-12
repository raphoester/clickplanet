package internal_grant_freezes_handler

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats/usecases/grant_freezes_usecase"
)

func New(useCase grant_freezes_usecase.Executor) GrantFreezesHandler {
	return GrantFreezesHandler{useCase: useCase}
}

// GrantFreezesHandler gives the freezes sold, and answers how many were kept: the same when asked again
// for a grant given, none at the most freezes held.
type GrantFreezesHandler struct {
	useCase grant_freezes_usecase.Executor
}

func (h GrantFreezesHandler) GrantFreezes(
	ctx context.Context, req *connect.Request[progressionv1.InternalGrantFreezesRequest],
) (*connect.Response[progressionv1.InternalGrantFreezesResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	// Coins has always sent an unqualified purchase ID. Keep its grant IDs unchanged.
	source, raw := stats.FromCoins, req.Msg.GetGrantId()
	if paid, ok := strings.CutPrefix(raw, string(stats.FromShekels)+":"); ok {
		if req.Msg.GetFreezes() != 1 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("a paid grant gives one freeze"))
		}
		source, raw = stats.FromShekels, paid
	}
	id, err := stats.FreezeGrantIDOf(source, raw)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	_, err = h.useCase.Execute(ctx, grant_freezes_usecase.In{
		Account: account, Grant: stats.FreezeGrant{ID: id, Freezes: req.Msg.GetFreezes()},
	})
	switch {
	case err == nil, errors.Is(err, stats.ErrGrantedAlready):
		return connect.NewResponse(&progressionv1.InternalGrantFreezesResponse{Kept: req.Msg.GetFreezes()}), nil
	case errors.Is(err, stats.ErrFreezesFull):
		return connect.NewResponse(&progressionv1.InternalGrantFreezesResponse{}), nil
	case errors.Is(err, stats.ErrNoFreezes):
		return nil, connect.NewError(connect.CodeInvalidArgument, stats.ErrNoFreezes)
	case errors.Is(err, stats.ErrNoStats):
		return nil, connect.NewError(connect.CodeFailedPrecondition, stats.ErrNoStats)
	default:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
}
