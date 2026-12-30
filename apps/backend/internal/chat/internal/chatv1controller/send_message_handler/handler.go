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
	message, err := h.send(ctx, req.Msg, req.Header().Get("User-Agent"), "")
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&chatv1.SendMessageResponse{Message: message}), nil
}

func (h SendMessageHandler) PostEmote(
	ctx context.Context,
	req *connect.Request[chatv1.PostEmoteRequest],
) (*connect.Response[chatv1.PostEmoteResponse], error) {
	if req.Msg.GetPackId() == "" {
		return nil, toConnect(messages.ErrInvalidMessage)
	}
	message, err := h.send(ctx, req.Msg.GetMessage(), req.Msg.GetUserAgent(), req.Msg.GetPackId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&chatv1.PostEmoteResponse{Message: message}), nil
}

func (h SendMessageHandler) send(
	ctx context.Context, req *chatv1.SendMessageRequest, userAgent, emotePack string,
) (*chatv1.ChatMessage, error) {
	room, err := messages.RoomOf(req.GetFlagRoom(), req.GetClashRoom())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	message, err := h.useCase.Execute(ctx, send_message_usecase.In{
		Account:   messages.AccountIDOf(cpctx.GetAccount(ctx)),
		Room:      room,
		CountryID: req.GetCountryId(),
		Text:      req.GetText(),
		EmotePack: emotePack,
		Gif:       chatmessage.Gif(req.GetGif()),
		ReplyTo:   messages.MessageID(req.GetReplyToMessageId()),
		UserAgent: userAgent,
	})
	if err != nil {
		return nil, toConnect(err)
	}

	return chatmessage.Encode(message), nil
}
