package rpc_shop_funnel_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query/rpc_shop_funnel"
)

type shop struct{ asked []string }

func (s *shop) GetSourceFunnel(
	_ context.Context, req *connect.Request[shopv1.GetSourceFunnelRequest],
) (*connect.Response[shopv1.GetSourceFunnelResponse], error) {
	s.asked = req.Msg.GetSources()
	return connect.NewResponse(&shopv1.GetSourceFunnelResponse{Funnels: []*shopv1.SourceFunnel{
		{Source: "mail:b", Opened: 2, Paid: 1}, {Source: "mail:a"},
	}}), nil
}

func TestTheShopsFunnelIsCountedPerSourceAsked(t *testing.T) {
	asked := &shop{}

	counted, err := rpc_shop_funnel.New(asked).Funnel(t.Context(), []string{"mail:a", "mail:b"})
	require.NoError(t, err)

	assert.Equal(t, []string{"mail:a", "mail:b"}, asked.asked)
	assert.Equal(t, map[string]mailings_query.Counted{"mail:a": {}, "mail:b": {Opened: 2, Paid: 1}}, counted)
}
