package get_void_rehearsal_handler

import (
	"context"

	"connectrpc.com/connect"

	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/rehearsal"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

type Reader interface{ Read() rehearsal.Status }

type GetVoidRehearsalHandler struct{ room Reader }

func New(room Reader) GetVoidRehearsalHandler {
	return GetVoidRehearsalHandler{room: room}
}

func (h GetVoidRehearsalHandler) GetVoidRehearsal(context.Context, *connect.Request[voidv1.GetVoidRehearsalRequest]) (*connect.Response[voidv1.GetVoidRehearsalResponse], error) {
	return connect.NewResponse(&voidv1.GetVoidRehearsalResponse{Event: voidmessage.Status(h.room.Read())}), nil
}
