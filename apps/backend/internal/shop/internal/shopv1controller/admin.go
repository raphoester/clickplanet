package shopv1controller

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpconnect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/save_commerce_inputs_handler"
)

type AdminService struct {
	get_commerce_report_handler.GetCommerceReportHandler
	get_journey_funnel_handler.GetJourneyFunnelHandler
	save_commerce_inputs_handler.SaveCommerceInputsHandler
}

var _ shopv1connect.AdminServiceHandler = AdminService{}

func NewOperatorInterceptor() connect.Interceptor {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			operator := cpctx.GetOperator(ctx)
			if operator.Account() == cpsession.NoAccount || operator.Client() != "" {
				return nil, connect.NewError(connect.CodePermissionDenied, errors.New("open Commerce from the backoffice"))
			}
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return next(ctx, req)
		}
	})
}

func NewAdminRateLimitInterceptor(limiter cpconnect.Limiter) connect.Interceptor {
	return cpconnect.NewRateLimitInterceptor(limiter, errors.New("too many commerce calls, wait and try again"),
		shopv1connect.AdminServiceGetCommerceReportProcedure, shopv1connect.AdminServiceSaveCommerceInputsProcedure,
		shopv1connect.AdminServiceGetJourneyFunnelProcedure)
}
