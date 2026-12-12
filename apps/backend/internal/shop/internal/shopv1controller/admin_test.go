package shopv1controller_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1/shopv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/commerce/usecases/save_inputs_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_commerce_report_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/save_commerce_inputs_handler"
)

type request struct {
	connect.AnyRequest
	procedure string
}

func (r request) Spec() connect.Spec { return connect.Spec{Procedure: r.procedure} }

func TestOnlyTheBackofficeOperatorMaySpendTheCommerceBudget(t *testing.T) {
	id := cpsession.AccountID{15: 1}
	for _, procedure := range []string{
		shopv1connect.AdminServiceGetCommerceReportProcedure, shopv1connect.AdminServiceSaveCommerceInputsProcedure,
		shopv1connect.AdminServiceGetJourneyFunnelProcedure,
	} {
		limiter := cpratelimit.New("commerce", cpratelimit.Config{Burst: 1}, cptime.NewFixedClock(time.Now()))
		next := shopv1controller.NewAdminRateLimitInterceptor(limiter).WrapUnary(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
			_, ok := ctx.Deadline()
			assert.True(t, ok)
			return connect.NewResponse(&emptypb.Empty{}), nil
		})
		call := shopv1controller.NewOperatorInterceptor().WrapUnary(next)
		req := request{procedure: procedure}
		_, err := call(t.Context(), req)
		require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
		_, err = call(cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(id, "Claude")), req)
		require.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
		ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(id, ""))
		_, err = call(ctx, req)
		require.NoError(t, err)
		_, err = call(ctx, req)
		require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	}
}

type report struct{ err error }

func (r report) Report(context.Context, time.Time) (*shopv1.GetCommerceReportResponse, error) {
	return &shopv1.GetCommerceReportResponse{}, r.err
}

func TestAReportIsNotCachedOrReturnedInPart(t *testing.T) {
	clock := cptime.NewFixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	req := connect.NewRequest(&shopv1.GetCommerceReportRequest{Month: "2026-11"})
	answer, err := get_commerce_report_handler.New(report{}, clock).GetCommerceReport(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, "no-store", answer.Header().Get("Cache-Control"))

	large := report{err: get_commerce_report_handler.ErrTooLarge}
	answer, err = get_commerce_report_handler.New(large, clock).GetCommerceReport(t.Context(), req)
	require.Equal(t, connect.CodeResourceExhausted, connect.CodeOf(err))
	assert.Nil(t, answer)
}

type changed struct{ got save_inputs_usecase.In }

func (s *changed) Execute(_ context.Context, in save_inputs_usecase.In) error {
	s.got = in
	return save_inputs_usecase.ErrChanged
}

func TestCommerceRefusesOpenMonthsAndStaleWrites(t *testing.T) {
	reader := get_commerce_report_handler.New(nil, cptime.NewFixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)))
	_, err := reader.GetCommerceReport(t.Context(), connect.NewRequest(&shopv1.GetCommerceReportRequest{Month: "2026-12"}))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))

	saver := &changed{}
	writer := save_commerce_inputs_handler.New(saver)
	id := cpsession.AccountID{15: 1}
	ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(id, ""))
	_, err = writer.SaveCommerceInputs(ctx, connect.NewRequest(&shopv1.SaveCommerceInputsRequest{}))
	require.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	net := int64(0)
	_, err = writer.SaveCommerceInputs(ctx, connect.NewRequest(&shopv1.SaveCommerceInputsRequest{
		Month: "2026-11", Currency: "eur", Inputs: &shopv1.CommerceInputs{Revision: 2, NetSettlement: &net},
	}))
	require.Equal(t, connect.CodeAborted, connect.CodeOf(err))
	assert.Equal(t, id, saver.got.Operator)
	assert.Equal(t, &net, saver.got.Net)
	assert.Equal(t, uint32(2), saver.got.Revision)
}
