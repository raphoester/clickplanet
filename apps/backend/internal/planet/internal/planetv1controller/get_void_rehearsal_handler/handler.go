package get_void_rehearsal_handler

import (
	"context"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/voidmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/rehearsal"
)

type Reader interface{ Read() rehearsal.Status }

type GetVoidRehearsalHandler struct{ room Reader }

func New(room Reader) GetVoidRehearsalHandler {
	return GetVoidRehearsalHandler{room: room}
}

func (h GetVoidRehearsalHandler) GetVoidRehearsal(context.Context, *connect.Request[planetv1.GetVoidRehearsalRequest]) (*connect.Response[planetv1.GetVoidRehearsalResponse], error) {
	return connect.NewResponse(&planetv1.GetVoidRehearsalResponse{Event: voidmessage.Status(h.room.Read())}), nil
}
