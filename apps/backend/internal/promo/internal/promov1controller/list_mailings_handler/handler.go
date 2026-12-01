package list_mailings_handler

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
)

var ErrNoSince = errors.New("since is required")

type Query interface {
	Mailings(ctx context.Context, since time.Time) (*promov1.ListMailingsResponse, error)
}

func New(query Query) ListMailingsHandler {
	return ListMailingsHandler{query: query}
}

type ListMailingsHandler struct {
	query Query
}

func (h ListMailingsHandler) ListMailings(
	ctx context.Context, req *connect.Request[promov1.ListMailingsRequest],
) (*connect.Response[promov1.ListMailingsResponse], error) {
	if req.Msg.GetSince() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrNoSince)
	}
	mailings, err := h.query.Mailings(ctx, req.Msg.GetSince().AsTime())
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(mailings), nil
}
