package send_emote_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type Collection interface {
	OwnsEmotePack(context.Context, orders.AccountID, cosmetics.ItemID) (bool, error)
}

type Chat interface {
	PostEmote(context.Context, *connect.Request[chatv1.PostEmoteRequest]) (*connect.Response[chatv1.PostEmoteResponse], error)
}

type SendEmoteHandler struct {
	Collection Collection
	Chat       Chat
}

func (h SendEmoteHandler) SendEmote(
	ctx context.Context,
	req *connect.Request[shopv1.SendEmoteRequest],
) (*connect.Response[shopv1.SendEmoteResponse], error) {
	buyer, err := cosmeticmessage.Buyer(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodePermissionDenied, orders.ErrGuest)
	}
	pack := req.Msg.GetPackId()
	if pack == "" || req.Msg.GetMessage().GetText() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, cosmetics.ErrUnavailable)
	}
	owned, err := h.Collection.OwnsEmotePack(ctx, buyer, cosmetics.ItemID(pack))
	if err != nil {
		return nil, fmt.Errorf("check emote ownership: %w", err)
	}
	if !owned {
		return nil, connect.NewError(connect.CodeInvalidArgument, cosmetics.ErrNotOwned)
	}
	sent, err := h.Chat.PostEmote(ctx, connect.NewRequest(&chatv1.PostEmoteRequest{
		AccountId: buyer.String(),
		SourceIp:  cpctx.GetSourceIP(ctx),
		UserAgent: req.Header().Get("User-Agent"),
		PackId:    pack,
		Message:   req.Msg.GetMessage(),
	}))
	if err != nil {
		return nil, fmt.Errorf("post emote in chat: %w", err)
	}
	return connect.NewResponse(&shopv1.SendEmoteResponse{Message: sent.Msg.GetMessage()}), nil
}
