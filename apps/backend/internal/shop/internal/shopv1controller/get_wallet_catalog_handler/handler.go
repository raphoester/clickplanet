package get_wallet_catalog_handler

import (
	"context"

	"connectrpc.com/connect"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Catalog interface {
	LiveMode() bool
	Offers() []wallet.Offer
}

type GetWalletCatalogHandler struct {
	Catalog      Catalog
	Enabled      bool
	TopUpsPaused bool
}

func (h GetWalletCatalogHandler) GetWalletCatalog(
	context.Context, *connect.Request[shopv1.GetWalletCatalogRequest],
) (*connect.Response[shopv1.GetWalletCatalogResponse], error) {
	answer := &shopv1.GetWalletCatalogResponse{
		Enabled: h.Catalog != nil && h.Enabled, LiveMode: h.Catalog != nil && h.Catalog.LiveMode(),
		TopUpsPaused: h.TopUpsPaused,
	}
	if answer.Enabled {
		packs := wallet.Packs()
		answer.ReferenceUnitCents = packs[0].Cents / packs[0].Quantity
		for _, pack := range packs {
			answer.Packs = append(answer.Packs, &shopv1.ShekelPack{Quantity: pack.Quantity, Cents: pack.Cents})
		}
		for _, offer := range h.Catalog.Offers() {
			answer.Offers = append(answer.Offers, &shopv1.ShekelOffer{Sku: offer.SKU, Cost: offer.Cost})
		}
	}
	response := connect.NewResponse(answer)
	response.Header().Set("Cache-Control", "no-store")
	return response, nil
}
