package get_journey_funnel_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_journey_funnel_handler"
)

func TestNoQueryWithoutAnOperatorAndBoundedFilters(t *testing.T) {
	h := get_journey_funnel_handler.New(nil)
	_, err := h.GetJourneyFunnel(t.Context(), connect.NewRequest(&shopv1.GetJourneyFunnelRequest{Days: 1}))
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	ctx := cpctx.AddOperatorToContext(t.Context(), cpctx.OperatorOf(cpsession.AccountID{15: 1}, ""))
	for _, f := range []*shopv1.GetJourneyFunnelRequest{{}, {Days: 15}, {Days: 7, AccountType: "wrong"}, {Days: 7, Tenure: "wrong"}, {Days: 7, Source: "guess"}} {
		_, err = h.GetJourneyFunnel(ctx, connect.NewRequest(f))
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	}
}
