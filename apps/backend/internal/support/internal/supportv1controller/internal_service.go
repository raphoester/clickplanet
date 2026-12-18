package supportv1controller

import (
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1/supportv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/get_report_outcomes_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/internal_decide_report_handler"
)

type InternalService struct {
	get_report_outcomes_handler.GetReportOutcomesHandler
	internal_decide_report_handler.DecideReportHandler
}

var _ supportv1connect.InternalServiceHandler = InternalService{}
