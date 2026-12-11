package arbitrationv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/arbitrate_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/record_past_handler"
)

type InternalService struct {
	arbitrate_handler.ArbitrateHandler
	record_past_handler.RecordPastHandler
}

var _ arbitrationv1connect.InternalServiceHandler = InternalService{}
