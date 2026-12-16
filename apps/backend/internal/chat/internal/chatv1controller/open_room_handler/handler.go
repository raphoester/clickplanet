package open_room_handler

import (
	"context"

	"connectrpc.com/connect"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/chatroom"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms"
)

type UseCase interface {
	Execute(ctx context.Context, room messages.Room, kind rooms.Kind) error
}

func New(useCase UseCase) OpenRoomHandler {
	return OpenRoomHandler{useCase: useCase}
}

type OpenRoomHandler struct {
	useCase UseCase
}

func (h OpenRoomHandler) OpenRoom(
	ctx context.Context,
	req *connect.Request[chatv1.OpenRoomRequest],
) (*connect.Response[chatv1.OpenRoomResponse], error) {
	room, kind, err := chatroom.Of(req.Msg.GetKind(), req.Msg.GetRoomId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, room, kind); err != nil {
		return nil, err //nolint:wrapcheck // a storage failure is the error net's to answer.
	}
	return connect.NewResponse(&chatv1.OpenRoomResponse{}), nil
}
