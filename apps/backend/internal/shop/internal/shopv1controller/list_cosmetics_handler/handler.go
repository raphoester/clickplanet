package list_cosmetics_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/cosmeticmessage"
)

type ListCosmeticsHandler struct {
	Catalog cosmetics.Catalog
	Clock   cptime.Clock
}

func (h ListCosmeticsHandler) ListCosmetics(
	context.Context,
	*connect.Request[shopv1.ListCosmeticsRequest],
) (*connect.Response[shopv1.ListCosmeticsResponse], error) {
	answer := &shopv1.ListCosmeticsResponse{}
	for _, o := range h.Catalog.Offers(h.Clock.Now()) {
		offer, err := cosmeticmessage.Offer(o, h.Catalog.LiveMode)
		if err != nil {
			return nil, fmt.Errorf("list cosmetic offer: %w", err)
		}
		answer.Offers = append(answer.Offers, offer)
	}
	return connect.NewResponse(answer), nil
}
