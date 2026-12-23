package control_void_rehearsal_handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/lab"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

type Controller interface {
	Control(rehearsal.Order) (rehearsal.Status, error)
}

type ControlVoidRehearsalHandler struct{ room Controller }

func New(room Controller) ControlVoidRehearsalHandler { return ControlVoidRehearsalHandler{room: room} }

func (h ControlVoidRehearsalHandler) ControlVoidRehearsal(
	_ context.Context, req *connect.Request[voidv1.ControlVoidRehearsalRequest],
) (*connect.Response[voidv1.ControlVoidRehearsalResponse], error) {
	m := req.Msg
	order := rehearsal.Order{Revision: m.GetRevision(), Action: m.GetAction()}
	if c := m.GetControls(); c != nil {
		settings, err := voidmessage.Settings(c)
		if err != nil {
			return nil, err //nolint:wrapcheck // Return the classified Connect error directly.
		}
		order.Controls = settings
	}
	if p := m.GetPlayers(); p != nil {
		order.Players = &lab.Options{
			Others: int(p.GetCount()), Effort: int(p.GetEffort()), Tactics: lab.Tactics(p.GetTactics()),
			Pattern: lab.Pattern(p.GetPattern()), Seed: uint64(p.GetSeed()), Scenario: lab.Scenario(p.GetScenario()),
		}
	}
	s, err := h.room.Control(order)
	switch {
	case err == nil:
		return connect.NewResponse(&voidv1.ControlVoidRehearsalResponse{Event: voidmessage.Status(s)}), nil
	case errors.Is(err, rehearsal.ErrStale):
		return nil, connect.NewError(connect.CodeAborted, rehearsal.ErrStale)
	case errors.Is(err, rehearsal.ErrState):
		return nil, connect.NewError(connect.CodeFailedPrecondition, rehearsal.ErrState)
	case errors.Is(err, rehearsal.ErrOrder):
		return nil, connect.NewError(connect.CodeInvalidArgument, rehearsal.ErrOrder)
	case errors.Is(err, organism.ErrSettings):
		return nil, connect.NewError(connect.CodeInvalidArgument, organism.ErrSettings)
	case errors.Is(err, lab.ErrOptions):
		return nil, connect.NewError(connect.CodeInvalidArgument, lab.ErrOptions)
	default:
		return nil, fmt.Errorf("control rehearsal: %w", err)
	}
}
