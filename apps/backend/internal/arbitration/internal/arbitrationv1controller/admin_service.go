package arbitrationv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1/arbitrationv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/erase_call_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/evaluation_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_call_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_call_picture_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/list_calls_handler"
)

type AdminService struct {
	evaluation_handler.Admin
	list_calls_handler.ListCallsHandler
	get_call_handler.GetCallHandler
	get_call_picture_handler.GetCallPictureHandler
	erase_call_handler.EraseCallHandler
}

var _ arbitrationv1connect.AdminServiceHandler = AdminService{}
