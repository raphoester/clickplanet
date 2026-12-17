package clash_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

func TestOneSeatPerNetwork(t *testing.T) {
	home, other := clash.NetworkOf("203.0.113.7"), clash.NetworkOf("2001:db8::/64")

	t.Run("same network and another country is refused", func(t *testing.T) {
		l := opened(t, 2)
		require.NoError(t, l.JoinFrom(bob, "de", 3, home, nil, rules(t)))
		require.ErrorIs(t, l.JoinFrom(cleo, "it", 3, home, nil, rules(t)), clash.ErrSameNetwork)
	})

	t.Run("same network as the organiser is refused", func(t *testing.T) {
		l := opened(t, 2)
		l.SeatOn(ada, home)
		require.ErrorIs(t, l.JoinFrom(bob, "de", 3, home, nil, rules(t)), clash.ErrSameNetwork)
	})

	t.Run("another network is allowed", func(t *testing.T) {
		l := opened(t, 2)
		l.SeatOn(ada, home)
		require.NoError(t, l.JoinFrom(bob, "de", 3, other, nil, rules(t)))
	})

	t.Run("a seat that left frees its network", func(t *testing.T) {
		l := opened(t, 2)
		require.NoError(t, l.JoinFrom(bob, "de", 3, home, nil, rules(t)))
		require.NoError(t, l.Leave(bob, now))
		require.NoError(t, l.JoinFrom(cleo, "it", 3, home, nil, rules(t)))
	})
}
