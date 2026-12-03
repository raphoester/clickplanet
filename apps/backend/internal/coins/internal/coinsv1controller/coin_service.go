package coinsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1/coinsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_flag_time_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/buy_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_offers_handler"
)

type CoinService struct {
	get_balance_handler.GetBalanceHandler
	get_offers_handler.GetOffersHandler
	buy_handler.BuyHandler
	buy_flag_time_handler.BuyFlagTimeHandler
}

var _ coinsv1connect.CoinServiceHandler = CoinService{}
