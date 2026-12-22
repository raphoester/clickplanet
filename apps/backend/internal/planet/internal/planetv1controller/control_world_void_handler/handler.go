package control_world_void_handler

import (
	"context"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
)

type Controller interface {
	ControlWorldVoid(context.Context, world.Order) (world.Status, error)
}
type ControlWorldVoidHandler struct{ board Controller }

func New(board Controller) ControlWorldVoidHandler { return ControlWorldVoidHandler{board: board} }

func (h ControlWorldVoidHandler) ControlWorldVoid(ctx context.Context, req *connect.Request[planetv1.ControlWorldVoidRequest]) (*connect.Response[planetv1.ControlWorldVoidResponse], error) {
	m := req.Msg
	o := world.Order{
		Revision: m.GetRevision(), Board: clicks.BoardName(m.GetBoard()), Action: m.GetAction(),
		Origin: m.GetOrigin(), Spore: m.GetSpore(), Fronts: m.GetFronts(), ExtraTiles: m.GetExtraTiles(),
	}
	if c := m.GetControls(); c != nil {
		settings, err := voidmessage.Settings(c)
		if err != nil {
			return nil, err //nolint:wrapcheck // Return the classified Connect error directly.
		}
		o.Controls = settings
	}
	s, err := h.board.ControlWorldVoid(ctx, o)
	if err != nil {
		return nil, voidmessage.WorldError(err) //nolint:wrapcheck // Return the classified Connect error directly.
	}
	return connect.NewResponse(&planetv1.ControlWorldVoidResponse{Event: voidmessage.WorldStatus(s)}), nil
}
