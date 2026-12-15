package leave_practice_handler

import (
	"context"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
)

type Practice interface {
	Leave(account minigame.AccountID)
}

func New(planes Practice, loops Practice) LeavePracticeHandler {
	return LeavePracticeHandler{planes: planes, loops: loops}
}

type LeavePracticeHandler struct {
	planes Practice
	loops  Practice
}

func (h LeavePracticeHandler) LeavePractice(
	ctx context.Context,
	req *connect.Request[minigamesv1.LeavePracticeRequest],
) (*connect.Response[minigamesv1.LeavePracticeResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	if req.Msg.GetGame() == minigamesv1.Game_GAME_LOOP {
		h.loops.Leave(pilot)
	} else {
		h.planes.Leave(pilot)
	}
	return connect.NewResponse(&minigamesv1.LeavePracticeResponse{}), nil
}
