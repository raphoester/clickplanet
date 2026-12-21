package arbitrationv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/arbitrate_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/latest_decisions_handler"
)

type InternalService struct {
	latest_decisions_handler.LatestDecisionsHandler
	arbitrate_handler.ArbitrateHandler
}

var _ arbitrationv1connect.InternalServiceHandler = InternalService{}
