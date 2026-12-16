package send_flag_inputs_handler

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flagmatches"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigamesv1controller/caller"
)

type Matches interface {
	Send(id minigame.MatchID, account minigame.AccountID, commands []flags.Command) error
}

func New(matches Matches) SendFlagInputsHandler {
	return SendFlagInputsHandler{matches: matches}
}

type SendFlagInputsHandler struct {
	matches Matches
}

func (h SendFlagInputsHandler) SendFlagInputs(
	ctx context.Context,
	req *connect.Request[minigamesv1.SendFlagInputsRequest],
) (*connect.Response[minigamesv1.SendFlagInputsResponse], error) {
	pilot, err := caller.PilotOf(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // already the connect error the caller reads.
	}
	match, err := minigame.MatchIDOf(req.Msg.GetMatchId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if len(req.Msg.GetCommands()) > flagmatches.MaxCommands {
		return nil, connect.NewError(connect.CodeInvalidArgument, flagmatches.ErrTooManyInOne)
	}
	commands := make([]flags.Command, len(req.Msg.GetCommands()))
	for k, c := range req.Msg.GetCommands() {
		commands[k] = flags.Command{Seq: c.GetSeq(), Want: c.GetWant(), Activate: flags.PickupKind(c.GetActivate())}
	}

	err = h.matches.Send(match, pilot, commands)
	switch {
	case errors.Is(err, flagmatches.ErrNotInMatch):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, flagmatches.ErrBadCommand), errors.Is(err, flagmatches.ErrTooManyInOne):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, err //nolint:wrapcheck // the error net answers it.
	}
	return connect.NewResponse(&minigamesv1.SendFlagInputsResponse{}), nil
}
