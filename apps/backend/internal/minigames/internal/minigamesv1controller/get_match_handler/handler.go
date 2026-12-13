package get_match_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/booked"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/minigamemessage"
)

type Booked interface {
	Where(ctx context.Context, match minigame.MatchID) (minigame.Ranking, bool, error)
}

func New(booked Booked) GetMatchHandler {
	return GetMatchHandler{booked: booked}
}

type GetMatchHandler struct {
	booked Booked
}

func (h GetMatchHandler) GetMatch(
	ctx context.Context,
	req *connect.Request[minigamesv1.GetMatchRequest],
) (*connect.Response[minigamesv1.GetMatchResponse], error) {
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	ranking, ended, err := h.booked.Where(ctx, match)
	switch {
	case errors.Is(err, booked.ErrUnknown):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&minigamesv1.GetMatchResponse{
		Ended: ended, Standings: minigamemessage.Standings(ranking),
	}), nil
}
