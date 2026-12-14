package send_inputs_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planematches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type Matches interface {
	Send(id minigame.MatchID, account minigame.AccountID, commands []planes.Command) error
}

func New(matches Matches) SendInputsHandler {
	return SendInputsHandler{matches: matches}
}

type SendInputsHandler struct {
	matches Matches
}

func (h SendInputsHandler) SendInputs(
	ctx context.Context,
	req *connect.Request[minigamesv1.SendInputsRequest],
) (*connect.Response[minigamesv1.SendInputsResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if len(req.Msg.GetCommands()) > planematches.MaxCommands {
		return nil, connect.NewError(connect.CodeInvalidArgument, planematches.ErrTooManyInOne)
	}
	commands := make([]planes.Command, len(req.Msg.GetCommands()))
	for k, c := range req.Msg.GetCommands() {
		steers := make([]float64, len(c.GetSteers()))
		for s, steer := range c.GetSteers() {
			steers[s] = float64(steer)
		}
		commands[k] = planes.Command{
			Seq: c.GetSeq(), Steers: steers, Loop: c.GetLoop(), Bombs: int(min(c.GetBombs(), 1<<16)), View: c.GetView(),
		}
	}

	err = h.matches.Send(match, pilot, commands)
	switch {
	case errors.Is(err, planematches.ErrNotInMatch):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, planematches.ErrBadCommand), errors.Is(err, planematches.ErrTooManyInOne):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&minigamesv1.SendInputsResponse{}), nil
}
