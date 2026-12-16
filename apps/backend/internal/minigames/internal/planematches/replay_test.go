package planematches

import (
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestRepeatedAndOutOfOrderBatchesPlayEachCommandOnceInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := live.NewHub()
		m := New(square{}, hub, shortRules(), cptime.SystemClock{})
		setup := setupOf()
		events, stop := hub.Listen(ada)
		defer stop()
		ended := make(chan error, 1)
		go func() {
			_, err := m.Play(t.Context(), setup)
			ended <- err
		}()
		require.IsType(t, live.MatchStarted{}, <-events)

		commands := []planes.Command{
			{Seq: 1, Steers: []float64{0.1}},
			{Seq: 2, Steers: []float64{0.2}},
			{Seq: 3, Steers: []float64{0.3}},
		}
		require.NoError(t, m.Send(setup.Match, ada, commands[:2]))
		require.NoError(t, m.Send(setup.Match, ada, commands[:1]))
		require.NoError(t, m.Send(setup.Match, ada, commands[:2]))
		require.NoError(t, m.Send(setup.Match, ada, commands[1:]))

		var played []uint32
		for len(played) < len(commands) {
			tick, ok := (<-events).(live.MatchTick)
			require.True(t, ok)
			if tick.Time > 0 {
				played = append(played, tick.Ack)
			}
		}
		require.Equal(t, []uint32{1, 2, 3}, played)
		require.NoError(t, <-ended)
	})
}
