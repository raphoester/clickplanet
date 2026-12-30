package send_message_handler

import (
	"context"

	"connectrpc.com/connect"
	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/chatv1controller/chatmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/usecases/send_message_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type UseCase interface {
	Execute(ctx context.Context, in send_message_usecase.In) (messages.Message, error)
}

func New(useCase UseCase) SendMessageHandler {
	return SendMessageHandler{useCase: useCase}
}

type SendMessageHandler struct {
	useCase UseCase
}

func (h SendMessageHandler) SendMessage(
	ctx context.Context,
	req *connect.Request[chatv1.SendMessageRequest],
) (*connect.Response[chatv1.SendMessageResponse], error) {
	room, err := messages.RoomOf(req.Msg.GetFlagRoom(), req.Msg.GetClashRoom())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	message, err := h.useCase.Execute(ctx, send_message_usecase.In{
		Account:   messages.AccountIDOf(cpctx.GetAccount(ctx)),
		Room:      room,
		CountryID: req.Msg.GetCountryId(),
		Text:      req.Msg.GetText(),
		Emote:     req.Msg.GetEmote(),
		Gif:       chatmessage.Gif(req.Msg.GetGif()),
		ReplyTo:   messages.MessageID(req.Msg.GetReplyToMessageId()),
		UserAgent: req.Header().Get("User-Agent"),
	})
	if err != nil {
		return nil, toConnect(err)
	}

	return connect.NewResponse(&chatv1.SendMessageResponse{
		Message: chatmessage.Encode(message),
	}), nil
}
