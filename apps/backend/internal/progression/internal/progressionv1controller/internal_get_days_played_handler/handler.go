package internal_get_days_played_handler

import (
	"context"

	"connectrpc.com/connect"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Query interface {
	DaysPlayed(ctx context.Context, account accounts.AccountID) (uint64, error)
}

func New(query Query) GetDaysPlayedHandler {
	return GetDaysPlayedHandler{query: query}
}

// GetDaysPlayedHandler answers the days an account played, for the coins' flag time.
type GetDaysPlayedHandler struct {
	query Query
}

func (h GetDaysPlayedHandler) GetDaysPlayed(
	ctx context.Context, req *connect.Request[progressionv1.InternalGetDaysPlayedRequest],
) (*connect.Response[progressionv1.InternalGetDaysPlayedResponse], error) {
	account, err := accounts.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	days, err := h.query.DaysPlayed(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}

	return connect.NewResponse(&progressionv1.InternalGetDaysPlayedResponse{DaysPlayed: days}), nil
}
