package shopv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_cosmetic_checkout_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/equip_cosmetic_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetic_order_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_worn_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/list_cosmetics_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/send_emote_handler"
)

type CosmeticService struct {
	list_cosmetics_handler.ListCosmeticsHandler
	get_my_cosmetics_handler.GetMyCosmeticsHandler
	get_worn_cosmetics_handler.GetWornCosmeticsHandler
	equip_cosmetic_handler.EquipCosmeticHandler
	create_cosmetic_checkout_handler.CreateCosmeticCheckoutHandler
	get_my_cosmetic_order_handler.GetMyCosmeticOrderHandler
	send_emote_handler.SendEmoteHandler
}

var _ shopv1connect.CosmeticServiceHandler = CosmeticService{}
