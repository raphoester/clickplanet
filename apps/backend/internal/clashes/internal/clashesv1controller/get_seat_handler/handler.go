package get_seat_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_seat_handler/seat_query"
)

type Query interface {
	Seat(ctx context.Context, clash uuid.UUID, account uuid.UUID) (seat_query.Seat, error)
}

func New(query Query) GetSeatHandler {
	return GetSeatHandler{query: query}
}

type GetSeatHandler struct {
	query Query
}

var (
	errNoClash   = errors.New("the clash is no UUID")
	errNoAccount = errors.New("the account is no UUID")
)

func (h GetSeatHandler) GetSeat(
	ctx context.Context,
	req *connect.Request[clashesv1.GetSeatRequest],
) (*connect.Response[clashesv1.GetSeatResponse], error) {
	clash, err := uuid.Parse(req.Msg.GetClashId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errNoClash)
	}
	account, err := uuid.Parse(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errNoAccount)
	}
	seat, err := h.query.Seat(ctx, clash, account)
	if errors.Is(err, seat_query.ErrNoClash) {
		return nil, connect.NewError(connect.CodeNotFound, seat_query.ErrNoClash)
	}
	if err != nil {
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&clashesv1.GetSeatResponse{Seated: seat.Seated, Over: seat.Over}), nil
}
