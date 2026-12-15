package e2e_test

import (
	"context"
	"math"
	"sync/atomic"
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
	ada := s.game.namedPlayer(t, "loop-ada", "LoopAda")
	bob := s.game.namedPlayer(t, "loop-bob", "LoopBob")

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
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the loop match start")
	require.Equal(t, clash, adaMatch.GetMatchId(), "the match is the clash's")
	assert.Equal(t, province, adaMatch.GetProvinceId())
	go ada.loop(t.Context(), clash, 0.7)
	go bob.loop(t.Context(), clash, -0.7)
	require.Eventually(t, func() bool { return bobHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond,
		"the server steers bob's head on its commands")
	_ = bobMatch

	over := nextOf(t, adaHears.overs, 2*time.Minute+10*time.Second, "the loop round ends at 2:00")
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

type loopHeard struct {
	matches chan *minigamesv1.LoopMatch
	overs   chan *minigamesv1.MatchOver
	acked   *atomic.Uint32
}

func (p *gamer) loopMatch() loopHeard {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	p.send(req.Header())
	stream, err := p.minigames().ListenForEvents(p.t.Context(), req)
	require.NoError(p.t, err)
	require.True(p.t, stream.Receive(), "the stream opens with a heartbeat: %v", stream.Err())

	heard := loopHeard{
		matches: make(chan *minigamesv1.LoopMatch, 4), overs: make(chan *minigamesv1.MatchOver, 4), acked: &atomic.Uint32{},
	}
	go func() {
		for stream.Receive() {
			switch event := stream.Msg().GetEvent().(type) {
			case *minigamesv1.MinigameEvent_LoopMatch:
				heard.matches <- event.LoopMatch
			case *minigamesv1.MinigameEvent_LoopTick:
				heard.acked.Store(max(heard.acked.Load(), event.LoopTick.GetAck()))
			case *minigamesv1.MinigameEvent_MatchOver:
				heard.overs <- event.MatchOver
			case *minigamesv1.MinigameEvent_Practice, *minigamesv1.MinigameEvent_Heartbeat,
				*minigamesv1.MinigameEvent_PlaneMatch, *minigamesv1.MinigameEvent_PlaneTick,
				*minigamesv1.MinigameEvent_MatchCalledOff:
			}
		}
	}()
	return heard
}

func (p *gamer) loop(ctx context.Context, match string, turn float64) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	var seq uint32
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			seq++
			want := math.Mod(float64(seq)*turn/15, 2*math.Pi)
			req := connect.NewRequest(&minigamesv1.SendLoopInputsRequest{MatchId: match,
				Commands: []*minigamesv1.LoopCommand{{Seq: seq, Want: want}}})
			p.send(req.Header())
			_, _ = p.minigames().SendLoopInputs(ctx, req)
		}
	}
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
