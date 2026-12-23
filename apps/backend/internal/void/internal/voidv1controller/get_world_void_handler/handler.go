package get_world_void_handler

import (
	"context"

	"connectrpc.com/connect"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

type Reader interface {
	WorldVoid(ctx context.Context, preview *world.Placement) (world.Status, error)
}
type GetWorldVoidHandler struct{ board Reader }

func New(board Reader) GetWorldVoidHandler { return GetWorldVoidHandler{board: board} }

func pin(c *voidv1.VoidCoordinates) (*cpterrain.Pin, bool) {
	if c == nil {
		return nil, true
	}
	if c.Latitude == nil || c.Longitude == nil {
		return nil, false
	}
	return &cpterrain.Pin{Latitude: c.GetLatitude(), Longitude: c.GetLongitude()}, true
}

func (h GetWorldVoidHandler) GetWorldVoid(ctx context.Context, req *connect.Request[voidv1.GetWorldVoidRequest]) (*connect.Response[voidv1.GetWorldVoidResponse], error) {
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
	s, err := h.board.WorldVoid(ctx, preview)
	if err != nil {
		return nil, voidmessage.WorldError(err) //nolint:wrapcheck // Return the classified Connect error directly.
	}
	return connect.NewResponse(&voidv1.GetWorldVoidResponse{Event: voidmessage.WorldStatus(s)}), nil
}
