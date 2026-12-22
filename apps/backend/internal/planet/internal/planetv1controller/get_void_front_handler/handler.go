package get_void_front_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type Reader interface {
	Front(invitation, account string, seen uint32) (rehearsal.PlayerView, error)
}

type GetVoidFrontHandler struct{ room Reader }

func New(room Reader) GetVoidFrontHandler { return GetVoidFrontHandler{room: room} }

func (h GetVoidFrontHandler) GetVoidFront(ctx context.Context, req *connect.Request[planetv1.GetVoidFrontRequest]) (*connect.Response[planetv1.GetVoidFrontResponse], error) {
	s, err := h.room.Front(req.Msg.GetInvitation(), cpctx.GetAccount(ctx), req.Msg.GetSeen())
	if err != nil {
		return nil, fmt.Errorf("join rehearsal: %w", voidmessage.Refusal(err))
	}
	return connect.NewResponse(&planetv1.GetVoidFrontResponse{Front: voidmessage.Front(s)}), nil
}
