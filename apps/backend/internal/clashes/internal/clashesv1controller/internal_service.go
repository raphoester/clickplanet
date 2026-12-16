package clashesv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/get_seat_handler"
)

type InternalService struct {
	get_seat_handler.GetSeatHandler
}

var _ clashesv1connect.InternalServiceHandler = InternalService{}
