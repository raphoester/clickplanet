package rpc_clashes_seats

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Clashes interface {
	GetSeat(
		ctx context.Context,
		req *connect.Request[clashesv1.GetSeatRequest],
	) (*connect.Response[clashesv1.GetSeatResponse], error)
}

const askTimeout = time.Second

func New(clashes Clashes) Seats {
	return Seats{clashes: clashes}
}

type Seats struct {
	clashes Clashes
}

var _ messages.Clashes = Seats{}

// A clash nobody opened, or clashes switched off, seats nobody and is over.
func (s Seats) Seat(ctx context.Context, clash uuid.UUID, account messages.AccountID) (messages.Seat, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	res, err := s.clashes.GetSeat(ctx, connect.NewRequest(&clashesv1.GetSeatRequest{
		ClashId: clash.String(), AccountId: account.String(),
	}))
	switch connect.CodeOf(err) {
	case connect.CodeNotFound, connect.CodeUnimplemented:
		return messages.Seat{Over: true}, nil
	}
	if err != nil {
		return messages.Seat{}, fmt.Errorf("failed to ask the clashes whether %s sits in clash %s: %w", account, clash, err)
	}
	return messages.Seat{Seated: res.Msg.GetSeated(), Over: res.Msg.GetOver()}, nil
}
