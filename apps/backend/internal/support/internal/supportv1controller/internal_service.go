package supportv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/internal_decide_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/link_report_decisions_handler"
)

type InternalService struct {
	internal_decide_report_handler.DecideReportHandler
	link_report_decisions_handler.LinkReportDecisionsHandler
}

var _ supportv1connect.InternalServiceHandler = InternalService{}
