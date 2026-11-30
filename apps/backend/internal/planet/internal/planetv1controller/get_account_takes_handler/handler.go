package get_account_takes_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

// Progression's backfill asks a page of its stats at a time.
const MaxAccounts = 500

var ErrTooManyAccounts = fmt.Errorf("more than %d accounts asked at once", MaxAccounts)

type Query interface {
	TakesBefore(
		ctx context.Context, accounts []ledger.AccountID, before map[ledger.AccountID]ledger.Position,
	) (*planetv1.GetAccountTakesResponse, error)
}

func New(query Query) GetAccountTakesHandler {
	return GetAccountTakesHandler{query: query}
}

type GetAccountTakesHandler struct {
	query Query
}

func (h GetAccountTakesHandler) GetAccountTakes(
	ctx context.Context,
	req *connect.Request[planetv1.GetAccountTakesRequest],
) (*connect.Response[planetv1.GetAccountTakesResponse], error) {
	asked := req.Msg.GetAccounts()
	if len(asked) > MaxAccounts {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrTooManyAccounts)
	}
	accounts := make([]ledger.AccountID, 0, len(asked))
	before := make(map[ledger.AccountID]ledger.Position, len(asked))
	for _, bound := range asked {
		account, err := ledger.AccountIDOf(bound.GetAccountId())
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		accounts = append(accounts, account)
		if bound.Before != nil {
			before[account] = ledger.Position(bound.GetBefore())
		}
	}
	takes, err := h.query.TakesBefore(ctx, accounts, before)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(takes), nil
}
