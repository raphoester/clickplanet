// Package rpc_shop_funnel asks the shop, in its words, the Stripe pages opened and paid per source.
package rpc_shop_funnel

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query"
)

type Shop interface {
	GetSourceFunnel(
		context.Context, *connect.Request[shopv1.GetSourceFunnelRequest],
	) (*connect.Response[shopv1.GetSourceFunnelResponse], error)
}

func New(shop Shop) Adapter {
	return Adapter{shop: shop}
}

type Adapter struct {
	shop Shop
}

var _ mailings_query.Funnel = Adapter{}

func (a Adapter) Funnel(ctx context.Context, sources []string) (map[string]mailings_query.Counted, error) {
	answer, err := a.shop.GetSourceFunnel(ctx, connect.NewRequest(&shopv1.GetSourceFunnelRequest{Sources: sources}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask the shop for its sources' funnel: %w", err)
	}
	counted := make(map[string]mailings_query.Counted, len(answer.Msg.GetFunnels()))
	for _, funnel := range answer.Msg.GetFunnels() {
		counted[funnel.GetSource()] = mailings_query.Counted{Opened: funnel.GetOpened(), Paid: funnel.GetPaid()}
	}
	return counted, nil
}
