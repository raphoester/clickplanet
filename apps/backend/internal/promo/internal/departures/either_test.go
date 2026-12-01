package departures_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
)

type leavers []departures.AccountID

func (l leavers) Leaving(context.Context, []departures.AccountID) ([]departures.AccountID, error) {
	return l, nil
}

// An account asked deleted before promo heard player's streams is leaving too: player says so at the send.
func TestAnAccountIsLeavingWhenPromoHeardItOrPlayerSaysSo(t *testing.T) {
	ada, bob, cyd := departures.AccountID{15: 1}, departures.AccountID{15: 2}, departures.AccountID{15: 3}

	leaving, err := departures.Either(leavers{ada, bob}, leavers{bob, cyd}).
		Leaving(t.Context(), []departures.AccountID{ada, bob, cyd, {15: 4}})
	require.NoError(t, err)
	assert.Equal(t, []departures.AccountID{ada, bob, cyd}, leaving, "once each")

	none, err := departures.Either(leavers{ada}, leavers{bob}).Leaving(t.Context(), nil)
	require.NoError(t, err)
	assert.Empty(t, none, "nobody asked, nobody asked of player")
}
