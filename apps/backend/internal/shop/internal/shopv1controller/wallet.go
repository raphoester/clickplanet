package shopv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/create_top_up_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_spend_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_streak_repair_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_top_up_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_my_wallet_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_wallet_catalog_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/spend_shekels_handler"
)

type WalletService struct {
	get_wallet_catalog_handler.GetWalletCatalogHandler
	get_my_wallet_handler.GetMyWalletHandler
	get_my_streak_repair_handler.GetMyStreakRepairHandler
	create_top_up_handler.CreateTopUpHandler
	get_my_top_up_handler.GetMyTopUpHandler
	spend_shekels_handler.SpendShekelsHandler
	get_my_spend_handler.GetMySpendHandler
}

var _ shopv1connect.WalletServiceHandler = WalletService{}
