package get_void_front_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

type Reader interface {
	Front(invitation, account string, seen uint32) (rehearsal.PlayerView, error)
}

type GetVoidFrontHandler struct{ room Reader }

func New(room Reader) GetVoidFrontHandler { return GetVoidFrontHandler{room: room} }

func (h GetVoidFrontHandler) GetVoidFront(ctx context.Context, req *connect.Request[voidv1.GetVoidFrontRequest]) (*connect.Response[voidv1.GetVoidFrontResponse], error) {
	s, err := h.room.Front(req.Msg.GetInvitation(), cpctx.GetAccount(ctx), req.Msg.GetSeen())
	if err != nil {
		return nil, fmt.Errorf("join rehearsal: %w", voidmessage.Refusal(err))
	}
	return connect.NewResponse(&voidv1.GetVoidFrontResponse{Front: voidmessage.Front(s)}), nil
}
