package e2e_test

import (
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
)

func (s *testSuite) TestALoopClashIsPlayedToTheEndAndTheWinnerTakesTheBets() {
	t := s.T()
	s.game.openClashesToAnyone(t)
	ada := s.game.namedPlayer(t, "loopclash-ada", "LoopClashAda")
	bob := s.game.namedPlayer(t, "loopclash-bob", "LoopClashBob")

	_, province, inside := s.game.provinceOf(t, 2*heldEach)
	for _, tile := range inside[:heldEach] {
		ada.click(tile, "fr")
	}
	bobTiles := inside[len(inside)-heldEach:]
	for _, tile := range bobTiles {
		bob.click(tile, "de")
	}

	adaHears, bobHears := ada.loopMatch(), bob.loopMatch()
	clash := ada.createClash(minigamesv1.Game_GAME_LOOP, province, 1, bet)
	assert.Equal(t, minigamesv1.Game_GAME_LOOP, bob.openClash(clash).GetGame(), "a joiner sees the game before it bets")
	bob.joinClash(clash)
	bob.setBet(clash, &clashesv1.Bet{EpicentreTileId: bobTiles[0], Count: bet})
	ada.markReady(clash)
	bob.markReady(clash)
	ada.lockClash(clash)

	adaMatch := nextOf(t, adaHears.matches, 15*time.Second, "the clash starts its loop match a second after the lock")
	nextOf(t, bobHears.matches, time.Second, "both pilots hear the loop match start")
	require.Equal(t, clash, adaMatch.GetMatchId(), "the match is the clash's")
	assert.Equal(t, province, adaMatch.GetProvinceId())
	go ada.steer(t.Context(), clash)
	go bob.steer(t.Context(), clash)
	require.Eventually(t, func() bool { return bobHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond,
		"the server steers bob's head on its commands")

	over := nextOf(t, adaHears.overs, matchRound+10*time.Second, "the loop round ends at its time")
	require.Len(t, over.GetStandings(), 2)
	winner := over.GetStandings()[0].GetCountryId()
	won, lost := ada, bob
	if winner == "de" {
		won, lost = bob, ada
	}

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Nil(c, ada.myClash(c), "a finished clash waits for no one")
	}, 10*time.Second, 100*time.Millisecond, "the reconciler reads the loop match's ranking and moves the bets")
	assert.Len(t, s.game.heldTilesOf(t, won.account(), inside[0]).GetTileIds(), heldEach+bet)
	assert.Len(t, s.game.heldTilesOf(t, lost.account(), inside[0]).GetTileIds(), heldEach-bet)
	ended := bob.myEndedClashes()
	require.Len(t, ended, 1)
	assert.Equal(t, minigamesv1.Game_GAME_LOOP, ended[0].GetClash().GetGame())
	assert.Equal(t, winner, ended[0].GetRanking()[0])
}

func (p *gamer) openClash(clash string) *clashesv1.Clash {
	p.t.Helper()

	res, err := p.clashes().ListCurrentClashes(p.t.Context(), connect.NewRequest(&clashesv1.ListCurrentClashesRequest{}))
	require.NoError(p.t, err)
	for _, open := range res.Msg.GetClashes() {
		if open.GetClashId() == clash {
			return open
		}
	}
	require.Failf(p.t, "no such open clash", "%s", clash)
	return nil
}
