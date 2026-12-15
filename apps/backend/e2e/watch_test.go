package e2e_test

import (
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
)

// A guest watches a clash's match from its start to its end: the match as it is, each tick, then the end the pilots
// hear, and the stream closes.
func (s *testSuite) TestAGuestWatchesAClashsMatchToItsEnd() {
	t := s.T()
	s.game.openClashesToAnyone(t)
	ada := s.game.namedPlayer(t, "watch-ada", "WatchAda")
	bob := s.game.namedPlayer(t, "watch-bob", "WatchBob")
	_, province, inside := s.game.provinceOf(t, 4*heldEach)
	for _, tile := range inside[heldEach : 2*heldEach] {
		ada.click(tile, "fr")
	}
	bobTiles := inside[2*heldEach : 3*heldEach]
	for _, tile := range bobTiles {
		bob.click(tile, "de")
	}

	adaHears := ada.planeMatch()
	clash := ada.createClash(province, 1, bet)
	bob.joinClash(clash)
	bob.setBet(clash, &clashesv1.Bet{EpicentreTileId: bobTiles[0], Count: bet})
	ada.markReady(clash)
	bob.markReady(clash)
	ada.lockClash(clash)
	match := nextOf(t, adaHears.matches, 15*time.Second, "the clash starts a second after every bet is locked")
	go ada.fly(t.Context(), match.GetMatchId(), 0)
	go bob.fly(t.Context(), match.GetMatchId(), 0)

	guest := s.game.newPlayer(t)
	req := connect.NewRequest(&minigamesv1.WatchMatchRequest{MatchId: clash})
	guest.send(req.Header())
	stream, err := guest.minigames().WatchMatch(t.Context(), req)
	require.NoError(t, err)
	var started *minigamesv1.PlaneMatch
	var over *minigamesv1.MatchOver
	ticks, sent := 0, 0
	for stream.Receive() {
		switch event := stream.Msg().GetEvent().(type) {
		case *minigamesv1.MinigameEvent_PlaneMatch:
			started = event.PlaneMatch
		case *minigamesv1.MinigameEvent_PlaneTick:
			ticks++
			sent = max(sent, len(event.PlaneTick.GetPlanes()))
		case *minigamesv1.MinigameEvent_MatchOver:
			over = event.MatchOver
		case *minigamesv1.MinigameEvent_Heartbeat, *minigamesv1.MinigameEvent_Practice, *minigamesv1.MinigameEvent_MatchCalledOff:
		}
	}

	require.NoError(t, stream.Err(), "the match's end closes the watch")
	require.NotNil(t, started)
	assert.True(t, started.GetWatching())
	assert.Len(t, started.GetPilots(), 2)
	assert.Greater(t, ticks, 30*100, "every tick of a 2:00 round")
	assert.Equal(t, 2, sent)
	require.NotNil(t, over, "the watcher hears the end")
	pilots := nextOf(t, adaHears.overs, 5*time.Second, "the pilots hear the end")
	assert.True(t, proto.Equal(pilots, over), "the watcher hears the ranking the pilots hear")
}
