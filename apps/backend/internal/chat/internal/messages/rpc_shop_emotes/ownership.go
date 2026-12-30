package rpc_shop_emotes

import (
	"context"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
)

type Ownership struct {
	Shop shopv1connect.InternalServiceClient
}

func (o Ownership) OwnsEmotePack(ctx context.Context, account messages.AccountID, pack string) (bool, error) {
	answer, err := o.Shop.OwnsEmotePack(ctx, connect.NewRequest(&shopv1.OwnsEmotePackRequest{
		AccountId: account.String(), ItemId: pack,
	}))
	if err != nil {
		return false, err
	}
	return answer.Msg.GetOwned(), nil
}
