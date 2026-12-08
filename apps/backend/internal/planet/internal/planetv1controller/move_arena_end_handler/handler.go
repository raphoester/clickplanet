package move_arena_end_handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
)

var ErrNoEnd = errors.New("an arena's end moves to a time")

type UseCase interface {
	Execute(ctx context.Context, id arenas.ID, endsAt time.Time) (arenas.Moving, bool, error)
}

func New(useCase UseCase) MoveArenaEndHandler {
	return MoveArenaEndHandler{useCase: useCase}
}

type MoveArenaEndHandler struct {
	useCase UseCase
}

func (h MoveArenaEndHandler) MoveArenaEnd(
	ctx context.Context,
	req *connect.Request[planetv1.MoveArenaEndRequest],
) (*connect.Response[planetv1.MoveArenaEndResponse], error) {
	id, err := arenas.ParseID(req.Msg.GetArenaId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if req.Msg.GetEndsAt() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%w: arena %s has no end", ErrNoEnd, id))
	}
	_, _, err = h.useCase.Execute(ctx, id, req.Msg.GetEndsAt().AsTime())
	switch {
	case errors.Is(err, arenas.ErrRefused):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers what is not the caller's fault.
	}
	return connect.NewResponse(&planetv1.MoveArenaEndResponse{}), nil
}
