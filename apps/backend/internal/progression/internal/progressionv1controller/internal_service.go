package progressionv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1/progressionv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_locked_kinds_handler"
)

type InternalService struct {
	get_locked_kinds_handler.GetLockedKindsHandler
}

var _ progressionv1connect.InternalServiceHandler = InternalService{}
