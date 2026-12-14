package get_wallet_catalog_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/packsale"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/walletmessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/wallet"
)

type Catalog interface {
	LiveMode() bool
	Offers() []wallet.Offer
	PaymentMethods(wallet.Quote, wallet.Country) []wallet.Method
	Tariff() wallet.Tariff
}

type GetWalletCatalogHandler struct {
	Catalog      Catalog
	Enabled      bool
	TopUpsPaused bool
}

func (h GetWalletCatalogHandler) GetWalletCatalog(
	ctx context.Context, req *connect.Request[shopv1.GetWalletCatalogRequest],
) (*connect.Response[shopv1.GetWalletCatalogResponse], error) {
	answer := &shopv1.GetWalletCatalogResponse{
		Enabled: h.Catalog != nil && h.Enabled, LiveMode: h.Catalog != nil && h.Catalog.LiveMode(),
		TopUpsPaused: h.TopUpsPaused,
	}
	if answer.Enabled {
		list := wallet.Packs()
		tariff := h.Catalog.Tariff()
		country := walletmessage.Country(req.Header())
		answer.ReferenceUnitCents = list[0].Cents / list[0].Quantity
		answer.SmallestTopUp = tariff.Smallest()
		if sale := tariff.Sale(); sale.On() {
			name, err := saleName(sale.Name())
			if err != nil {
				return nil, err
			}
			answer.Sale = &shopv1.ShekelSale{Name: name, PercentOff: sale.PercentOff(), EndsAt: timestamppb.New(sale.Until())}
		}
		for _, pack := range tariff.Packs() {
			item := &shopv1.ShekelPack{Quantity: pack.Quantity, Cents: pack.Cents}
			if pack.ListCents != 0 {
				item.ListCents = &pack.ListCents
			}
			if methods := h.Catalog.PaymentMethods(pack.Quote, country); !h.TopUpsPaused && len(methods) > 1 {
				item.Methods = walletmessage.Methods(methods)
			}
			answer.Packs = append(answer.Packs, item)
		}
		for _, offer := range h.Catalog.Offers() {
			answer.Offers = append(answer.Offers, &shopv1.ShekelOffer{Sku: offer.SKU, Cost: offer.Cost})
		}
	}
	response := connect.NewResponse(answer)
	response.Header().Set("Cache-Control", "no-store")
	return response, nil
}

func saleName(name packsale.Name) (shopv1.ShekelSaleName, error) {
	switch name {
	case packsale.Plain:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_SALE, nil
	case packsale.BlackFriday:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_BLACK_FRIDAY, nil
	case packsale.Christmas:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_CHRISTMAS, nil
	case packsale.NewYear:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_NEW_YEAR, nil
	case packsale.SeasonStart:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_SEASON_START, nil
	default:
		return shopv1.ShekelSaleName_SHEKEL_SALE_NAME_UNSPECIFIED, fmt.Errorf("no wire name for the sale %q", name)
	}
}
