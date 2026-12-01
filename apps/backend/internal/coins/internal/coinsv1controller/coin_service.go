package coinsv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1/coinsv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_balance_handler"
)

type CoinService struct {
	get_balance_handler.GetBalanceHandler
}

var _ coinsv1connect.CoinServiceHandler = CoinService{}
