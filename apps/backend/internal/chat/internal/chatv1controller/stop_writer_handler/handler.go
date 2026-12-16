package stop_writer_handler

import (
	"context"

	"connectrpc.com/connect"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/chatroom"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/rooms/usecases/change_writer_usecase"
)

type UseCase interface {
	Execute(ctx context.Context, in change_writer_usecase.In) error
}

func New(useCase UseCase) StopWriterHandler {
	return StopWriterHandler{useCase: useCase}
}

type StopWriterHandler struct {
	useCase UseCase
}

func (h StopWriterHandler) StopWriter(
	ctx context.Context,
	req *connect.Request[chatv1.StopWriterRequest],
) (*connect.Response[chatv1.StopWriterResponse], error) {
	room, kind, err := chatroom.Of(req.Msg.GetKind(), req.Msg.GetRoomId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	account, err := chatroom.AccountOf(req.Msg.GetAccountId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err := h.useCase.Execute(ctx, change_writer_usecase.In{
		Room: room, Kind: kind, Account: account,
		Change: change_writer_usecase.Stop(req.Msg.GetVersion(), req.Msg.GetFinal()),
	}); err != nil {
		return nil, err //nolint:wrapcheck // a storage failure is the error net's to answer.
	}
	return connect.NewResponse(&chatv1.StopWriterResponse{}), nil
}
