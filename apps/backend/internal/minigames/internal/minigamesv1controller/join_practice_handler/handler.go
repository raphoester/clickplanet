package join_practice_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/practice"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

const longestCountry = 32

var ErrLongCountry = errors.New("a country id is a flag's short id")

type Practice interface {
	Join(ctx context.Context, kind records.Kind, account minigame.AccountID, country minigame.Country) error
}

func New(rooms Practice) JoinPracticeHandler {
	return JoinPracticeHandler{rooms: rooms}
}

type JoinPracticeHandler struct {
	rooms Practice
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

	kind := records.Planes
	switch req.Msg.GetGame() {
	case minigamesv1.Game_GAME_LOOP:
		kind = records.Loops
	case minigamesv1.Game_GAME_FLAG:
		kind = records.Flags
	}
	err = h.rooms.Join(ctx, kind, pilot, minigame.Country(country))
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
