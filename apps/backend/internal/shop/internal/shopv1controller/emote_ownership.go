package shopv1controller

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
)

type EmoteOwnership struct {
	Collection interface {
		OwnsEmotePack(context.Context, orders.AccountID, cosmetics.ItemID) (bool, error)
	}
}

func (h EmoteOwnership) OwnsEmotePack(
	ctx context.Context, req *connect.Request[shopv1.OwnsEmotePackRequest],
) (*connect.Response[shopv1.OwnsEmotePackResponse], error) {
	account, err := uuid.Parse(req.Msg.GetAccountId())
	if err != nil || account == uuid.Nil || req.Msg.GetItemId() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("account and emote pack required"))
	}
	owned, err := h.Collection.OwnsEmotePack(ctx, orders.AccountID(account), cosmetics.ItemID(req.Msg.GetItemId()))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&shopv1.OwnsEmotePackResponse{Owned: owned}), nil
}
