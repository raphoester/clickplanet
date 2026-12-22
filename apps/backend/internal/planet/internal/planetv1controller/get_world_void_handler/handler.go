package get_world_void_handler

import (
	"context"

	"connectrpc.com/connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/world"
)

type Reader interface {
	WorldVoid(preview bool, origin uint32) (world.Status, error)
}
type GetWorldVoidHandler struct{ board Reader }

func New(board Reader) GetWorldVoidHandler { return GetWorldVoidHandler{board: board} }
func (h GetWorldVoidHandler) GetWorldVoid(_ context.Context, req *connect.Request[planetv1.GetWorldVoidRequest]) (*connect.Response[planetv1.GetWorldVoidResponse], error) {
	s, err := h.board.WorldVoid(req.Msg.GetPreview(), req.Msg.GetOrigin())
	if err != nil {
		return nil, voidmessage.WorldError(err) //nolint:wrapcheck // Return the classified Connect error directly.
	}
	return connect.NewResponse(&planetv1.GetWorldVoidResponse{Event: voidmessage.WorldStatus(s)}), nil
}
