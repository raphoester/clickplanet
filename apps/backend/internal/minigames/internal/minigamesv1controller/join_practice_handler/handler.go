package join_practice_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice"
)

const longestCountry = 32

var ErrLongCountry = errors.New("a country id is a flag's short id")

type Practice interface {
	Join(ctx context.Context, account minigame.AccountID, country minigame.Country) error
	Leave(account minigame.AccountID)
}

func New(planes Practice, loops Practice) JoinPracticeHandler {
	return JoinPracticeHandler{planes: planes, loops: loops}
}

type JoinPracticeHandler struct {
	planes Practice
	loops  Practice
}

func (h JoinPracticeHandler) JoinPractice(
	ctx context.Context,
	req *connect.Request[minigamesv1.JoinPracticeRequest],
) (*connect.Response[minigamesv1.JoinPracticeResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	country := req.Msg.GetCountryId()
	if len(country) > longestCountry {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrLongCountry)
	}

	room, other := h.planes, h.loops
	if req.Msg.GetGame() == minigamesv1.Game_GAME_LOOP {
		room, other = h.loops, h.planes
	}
	other.Leave(pilot)
	err = room.Join(ctx, pilot, minigame.Country(country))
	switch {
	case errors.Is(err, practice.ErrClosed):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, practice.ErrInMatch):
		return nil, connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, practice.ErrFull):
		return nil, connect.NewError(connect.CodeResourceExhausted, err)
	case errors.Is(err, practice.ErrCountryTaken):
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, practice.ErrNoCountry), errors.Is(err, practice.ErrNotPlayable):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&minigamesv1.JoinPracticeResponse{}), nil
}
