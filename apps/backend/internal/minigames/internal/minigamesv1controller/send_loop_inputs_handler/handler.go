package send_loop_inputs_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loopmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
)

type Matches interface {
	Send(id minigame.MatchID, account minigame.AccountID, commands []loops.Command) error
}

func New(matches Matches) SendLoopInputsHandler {
	return SendLoopInputsHandler{matches: matches}
}

type SendLoopInputsHandler struct {
	matches Matches
}

func (h SendLoopInputsHandler) SendLoopInputs(
	ctx context.Context,
	req *connect.Request[minigamesv1.SendLoopInputsRequest],
) (*connect.Response[minigamesv1.SendLoopInputsResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if len(req.Msg.GetCommands()) > loopmatches.MaxCommands {
		return nil, connect.NewError(connect.CodeInvalidArgument, loopmatches.ErrTooManyInOne)
	}
	commands := make([]loops.Command, len(req.Msg.GetCommands()))
	for k, c := range req.Msg.GetCommands() {
		commands[k] = loops.Command{Seq: c.GetSeq(), Want: c.GetWant()}
	}

	err = h.matches.Send(match, pilot, commands)
	switch {
	case errors.Is(err, loopmatches.ErrNotInMatch):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, loopmatches.ErrBadCommand), errors.Is(err, loopmatches.ErrTooManyInOne):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&minigamesv1.SendLoopInputsResponse{}), nil
}
