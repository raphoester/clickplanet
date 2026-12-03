package list_credits_handler

import (
	"context"

	"connectrpc.com/connect"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
)

type Query interface {
	Every(ctx context.Context, account catalog.AccountID) ([]*flagsv1.Credit, error)
}

func New(query Query) ListCreditsHandler {
	return ListCreditsHandler{query: query}
}

type ListCreditsHandler struct {
	query Query
}

func (h ListCreditsHandler) ListCredits(
	ctx context.Context,
	req *connect.Request[flagsv1.ListCreditsRequest],
) (*connect.Response[flagsv1.ListCreditsResponse], error) {
	account, err := catalog.ParseAccountID(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	list, err := h.query.Every(ctx, account)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&flagsv1.ListCreditsResponse{Credits: list}), nil
}
