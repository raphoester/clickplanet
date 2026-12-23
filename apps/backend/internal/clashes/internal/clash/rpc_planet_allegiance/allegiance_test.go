package rpc_planet_allegiance_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/rpc_planet_allegiance"
)

type planet struct{ held *planetv1.Allegiance }

func (p planet) GetAllegianceOf(context.Context, *connect.Request[planetv1.GetAllegianceOfRequest]) (*connect.Response[planetv1.GetAllegianceOfResponse], error) {
	return connect.NewResponse(&planetv1.GetAllegianceOfResponse{Allegiance: p.held}), nil
}

func TestStakesFollowTheFlagsPolicy(t *testing.T) {
	held := &planetv1.Allegiance{CountryId: "fr", Policy: &planetv1.FlagPolicy{NoStakes: true}}
	flags := rpc_planet_allegiance.New(planet{held})
	account := clash.AccountID{15: 1}
	got, err := flags.CountryOf(t.Context(), account)
	require.NoError(t, err)
	require.Empty(t, got)
	held.Policy = nil
	got, err = flags.CountryOf(t.Context(), account)
	require.NoError(t, err)
	require.Equal(t, clash.Country("fr"), got)
}
