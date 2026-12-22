package get_world_void_handler

import (
	"context"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
)

type Reader interface {
	WorldVoid(preview *world.Placement) (world.Status, error)
}
type GetWorldVoidHandler struct{ board Reader }

func New(board Reader) GetWorldVoidHandler { return GetWorldVoidHandler{board: board} }

func pin(c *planetv1.VoidCoordinates) (*clicks.Pin, bool) {
	if c == nil {
		return nil, true
	}
	if c.Latitude == nil || c.Longitude == nil {
		return nil, false
	}
	return &clicks.Pin{Latitude: c.GetLatitude(), Longitude: c.GetLongitude()}, true
}

func (h GetWorldVoidHandler) GetWorldVoid(_ context.Context, req *connect.Request[planetv1.GetWorldVoidRequest]) (*connect.Response[planetv1.GetWorldVoidResponse], error) {
	m := req.Msg
	var preview *world.Placement
	if m.GetPreview() {
		if len(m.GetExtraSites()) > organism.MaxFronts-2 {
			return nil, connect.NewError(connect.CodeInvalidArgument, world.ErrOrder)
		}
		first, ok := pin(m.GetOriginCoordinates())
		second, ok2 := pin(m.GetSporeCoordinates())
		if !ok || !ok2 {
			return nil, connect.NewError(connect.CodeInvalidArgument, world.ErrCoordinates)
		}
		preview = &world.Placement{Fronts: m.GetFronts(), Origin: m.GetOrigin(), Spore: m.GetSpore(), OriginPin: first, SporePin: second}
		for _, x := range m.GetExtraSites() {
			p, complete := pin(x.GetCoordinates())
			if !complete {
				return nil, connect.NewError(connect.CodeInvalidArgument, world.ErrCoordinates)
			}
			preview.ExtraSites = append(preview.ExtraSites, world.Site{Tile: x.GetTile(), Pin: p})
		}
	}
	s, err := h.board.WorldVoid(preview)
	if err != nil {
		return nil, voidmessage.WorldError(err) //nolint:wrapcheck // Return the classified Connect error directly.
	}
	return connect.NewResponse(&planetv1.GetWorldVoidResponse{Event: voidmessage.WorldStatus(s)}), nil
}
