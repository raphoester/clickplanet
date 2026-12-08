package rpc_player_leaving_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures/rpc_player_leaving"
)

type player struct{ asked []string }

func (p *player) GetLeaving(
	_ context.Context, req *connect.Request[playerv1.GetLeavingRequest],
) (*connect.Response[playerv1.GetLeavingResponse], error) {
	p.asked = req.Msg.GetAccountIds()
	return connect.NewResponse(&playerv1.GetLeavingResponse{AccountIds: req.Msg.GetAccountIds()[:1]}), nil
}

func TestPlayerSaysWhichAccountsAreLeaving(t *testing.T) {
	ada, bob := departures.AccountID{15: 1}, departures.AccountID{15: 2}
	asked := &player{}

	leaving, err := rpc_player_leaving.New(asked).Leaving(t.Context(), []departures.AccountID{ada, bob})
	require.NoError(t, err)

	assert.Equal(t, []string{ada.String(), bob.String()}, asked.asked)
	assert.Equal(t, []departures.AccountID{ada}, leaving)
}
