package shop

import (
	"errors"
	"net/http"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpbootstrap"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/cosmetics/postgres_cosmetics"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_cosmetic_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/equip_cosmetic_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler/order_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetics_handler/inventory_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_worn_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_worn_cosmetics_handler/worn_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/send_emote_handler"
)

type CosmeticsConfig struct {
	Enabled  bool
	LiveMode bool
	Offers   []cosmetics.Offer
}

func (c Config) acceptsCosmetics() bool {
	live, known := c.Stripe.keyMode()
	return c.Stripe.on() && known && live == c.Cosmetics.LiveMode
}

func (c Config) cosmeticCatalog() (cosmetics.Catalog, error) {
	if (c.Cosmetics.Enabled || c.Cosmetics.LiveMode) && !c.acceptsCosmetics() {
		return cosmetics.Catalog{}, errors.New("cosmetics require a webhook and Stripe key matching liveMode")
	}
	if !c.Cosmetics.Enabled {
		return cosmetics.Catalog{LiveMode: c.Cosmetics.LiveMode}, nil
	}
	catalog, err := cosmetics.NewCatalog(c.Cosmetics.Offers)
	catalog.LiveMode = c.Cosmetics.LiveMode
	catalog.WalletEnabled = c.Wallet.Enabled
	return catalog, err //nolint:wrapcheck // the caller names the config block.
}

func mountCosmetics(props cpbootstrap.Props, clock cptime.Clock, db cppg.Conn, catalog cosmetics.Catalog, sales *cosmetics.Sales, chat send_emote_handler.Chat) error {
	collection := postgres_cosmetics.New(db).InMode(catalog.LiveMode)
	service := shopv1controller.CosmeticService{
		ListCosmeticsHandler:          list_cosmetics_handler.ListCosmeticsHandler{Catalog: catalog, Clock: clock},
		GetMyCosmeticsHandler:         get_my_cosmetics_handler.GetMyCosmeticsHandler{Query: inventory_query.PostgresQuery{DB: db}},
		GetWornCosmeticsHandler:       get_worn_cosmetics_handler.GetWornCosmeticsHandler{Query: worn_query.PostgresQuery{DB: db}},
		EquipCosmeticHandler:          equip_cosmetic_handler.EquipCosmeticHandler{Collection: collection},
		CreateCosmeticCheckoutHandler: create_cosmetic_checkout_handler.CreateCosmeticCheckoutHandler{Sales: sales},
		GetMyCosmeticOrderHandler:     get_my_cosmetic_order_handler.GetMyCosmeticOrderHandler{Query: order_query.PostgresQuery{DB: db}},
		SendEmoteHandler:              send_emote_handler.SendEmoteHandler{Collection: collection, Chat: chat},
	}
	return props.RPC.Mount(func(options ...connect.HandlerOption) (string, http.Handler) {
		return shopv1connect.NewCosmeticServiceHandler(service, options...)
	}, cpconnect.NewSessionInterceptor(props.Sessions, clock, shopv1controller.ErrNoSession, nil,
		cpconnect.Identified(shopv1connect.CosmeticServiceGetMyCosmeticsProcedure),
		cpconnect.Identified(shopv1connect.CosmeticServiceGetMyCosmeticOrderProcedure),
		cpconnect.Identified(shopv1connect.CosmeticServiceEquipCosmeticProcedure),
		cpconnect.Identified(shopv1connect.CosmeticServiceCreateCosmeticCheckoutProcedure),
		cpconnect.Attested(shopv1connect.CosmeticServiceSendEmoteProcedure),
	))
}
