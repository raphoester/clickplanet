package stop_match_handler

import (
	"context"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
)

type Booked interface {
	Stop(match minigame.MatchID)
}

func New(booked Booked) StopMatchHandler {
	return StopMatchHandler{booked: booked}
}

type StopMatchHandler struct {
	booked Booked
}

func (h StopMatchHandler) StopMatch(
	_ context.Context,
	req *connect.Request[minigamesv1.StopMatchRequest],
) (*connect.Response[minigamesv1.StopMatchResponse], error) {
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	h.booked.Stop(match)
	return connect.NewResponse(&minigamesv1.StopMatchResponse{}), nil
}
