package get_last_seen_handler

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
)

type Query interface {
	LastSeenAt(ctx context.Context, account players.AccountID) (time.Time, error)
}

type Visits interface {
	LastVisitAt(account players.AccountID) time.Time
}

func New(visits Visits, query Query) GetLastSeenHandler {
	return GetLastSeenHandler{visits: visits, query: query}
}

type GetLastSeenHandler struct {
	visits Visits
	query  Query
}

func (h GetLastSeenHandler) GetLastSeen(
	ctx context.Context,
	req *connect.Request[playerv1.GetLastSeenRequest],
) (*connect.Response[playerv1.GetLastSeenResponse], error) {
	account, err := players.AccountIDOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	at := h.visits.LastVisitAt(account)
	if at.IsZero() {
		at, err = h.query.LastSeenAt(ctx, account)
		if err != nil {
			return nil, err //nolint:wrapcheck // the error net answers it.
		}
	}
	answer := &playerv1.GetLastSeenResponse{}
	if !at.IsZero() {
		answer.LastSeenAt = timestamppb.New(at)
	}
	return connect.NewResponse(answer), nil
}
