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
		require.NoError(t, l.JoinFrom(bob, "de", 3, home, rules(t)))
		require.ErrorIs(t, l.JoinFrom(cleo, "it", 3, home, rules(t)), clash.ErrSameNetwork)
	})

	t.Run("same network as the organiser is refused", func(t *testing.T) {
		l := opened(t, 2)
		l.SeatOn(ada, home)
		require.ErrorIs(t, l.JoinFrom(bob, "de", 3, home, rules(t)), clash.ErrSameNetwork)
	})

	t.Run("another network is allowed", func(t *testing.T) {
		l := opened(t, 2)
		l.SeatOn(ada, home)
		require.NoError(t, l.JoinFrom(bob, "de", 3, other, rules(t)))
	})

	t.Run("a seat that left frees its network", func(t *testing.T) {
		l := opened(t, 2)
		require.NoError(t, l.JoinFrom(bob, "de", 3, home, rules(t)))
		require.NoError(t, l.Leave(bob, now))
		require.NoError(t, l.JoinFrom(cleo, "it", 3, home, rules(t)))
	})

	t.Run("a test clash lets a tester in", func(t *testing.T) {
		l, err := clash.OpenTest(clash.NewID(), ada, "fr", 12, ohio, clash.GamePlane, 2, 0, []clash.TileID{}, rules(t), now)
		require.NoError(t, err)
		l.SeatOn(ada, home)
		require.NoError(t, l.JoinFrom(bob, "de", 3, home, rules(t)))
	})
}
