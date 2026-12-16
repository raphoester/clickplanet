package e2e_test

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
)

func (s *testSuite) TestAFlagChasePaysTheTeamThatHeldTheFlagLongest() {
	t := s.T()
	s.game.openClashesToAnyone(t)
	ada := s.game.namedPlayer(t, "flag-ada", "FlagAda")
	bob := s.game.namedPlayer(t, "flag-bob", "FlagBob")
	guest := s.game.newPlayer(t)
	_, province, inside := s.game.provinceOf(t, 6*heldEach)
	adaTiles, bobTiles := inside[2*heldEach:3*heldEach], inside[3*heldEach:4*heldEach]
	for _, tile := range adaTiles {
		ada.click(tile, "fr")
	}
	for _, tile := range bobTiles {
		bob.click(tile, "de")
	}

	ctx, cancel := context.WithTimeout(t.Context(), matchRound+30*time.Second)
	defer cancel()
	listen := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	ada.send(listen.Header())
	stream, err := ada.minigames().ListenForEvents(ctx, listen)
	require.NoError(t, err)
	require.True(t, stream.Receive())
	id := ada.createClash(minigamesv1.Game_GAME_FLAG, province, 1, bet)
	require.Equal(t, minigamesv1.Game_GAME_FLAG, bob.openClash(id).GetGame())
	bob.joinClash(id)
	bob.setBet(id, &clashesv1.Bet{EpicentreTileId: bobTiles[0], Count: bet})
	ada.markReady(id)
	bob.markReady(id)
	ada.lockClash(id)

	var result *minigamesv1.MatchOver
	var started, sent, watched bool
	for result == nil && stream.Receive() {
		msg := stream.Msg()
		if m := msg.GetFlagMatch(); m != nil {
			require.Equal(t, id, m.GetMatchId())
			require.Len(t, m.GetPilots(), 2)
			started = true
		}
		if tick := msg.GetFlagTick(); tick != nil && tick.GetState().GetStreak() >= 10 {
			require.True(t, started)
			if !sent {
				req := connect.NewRequest(&minigamesv1.SendFlagInputsRequest{
					MatchId: id, Commands: []*minigamesv1.LoopCommand{{Seq: 1, Want: 1}},
				})
				ada.send(req.Header())
				_, err = ada.minigames().SendFlagInputs(ctx, req)
				require.NoError(t, err)
				sent = true
			}
			if !watched && tick.GetAck() == 1 {
				guest.watchFlag(ctx, id)
				watched = true
			}
		}
		result = msg.GetMatchOver()
	}
	require.True(t, watched, "a spectator joined after the pilot's first acknowledged steer")
	require.Len(t, result.GetStandings(), 2)
	first, second := result.GetStandings()[0], result.GetStandings()[1]
	require.Positive(t, first.GetTiles(), "a country recorded possession")
	assert.GreaterOrEqual(t, first.GetTiles(), second.GetTiles())
	for _, standing := range result.GetStandings() {
		best := int(standing.GetKills())
		assert.Len(t, standing.GetFlagTrail(), min(best, 6+best*36/100))
	}
	won, lost := ada, bob
	if first.GetCountryId() == "de" {
		won, lost = bob, ada
	}
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Nil(c, ada.myClash(c))
	}, 10*time.Second, 100*time.Millisecond)
	assert.Len(t, s.game.heldTilesOf(t, won.account(), inside[0]).GetTileIds(), heldEach+bet)
	assert.Len(t, s.game.heldTilesOf(t, lost.account(), inside[0]).GetTileIds(), heldEach-bet)
}

func (p *gamer) watchFlag(ctx context.Context, id string) {
	p.t.Helper()
	req := connect.NewRequest(&minigamesv1.WatchMatchRequest{MatchId: id})
	p.send(req.Header())
	stream, err := p.minigames().WatchMatch(ctx, req)
	require.NoError(p.t, err)
	defer func() { _ = stream.Close() }()
	var match *minigamesv1.FlagMatch
	for stream.Receive() {
		if m := stream.Msg().GetFlagMatch(); m != nil {
			match = m
		}
		if stream.Msg().GetFlagTick() != nil {
			break
		}
	}
	require.True(p.t, match.GetWatching())
	require.NotEmpty(p.t, match.GetTrail())
	assert.Len(p.t, match.GetTrail(), int(match.GetState().GetTrailCount()))
}
