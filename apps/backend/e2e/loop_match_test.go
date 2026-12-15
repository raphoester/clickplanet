package e2e_test

import (
	"context"
	"math"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
)

func (s *testSuite) TestTwoPilotsPlayAPracticeLoopMatchToAStrictRanking() {
	t := s.T()
	ada := s.game.namedPlayer(t, "loop-ada", "LoopAda")
	bob := s.game.namedPlayer(t, "loop-bob", "LoopBob")
	adaHears, bobHears := ada.loopMatch(), bob.loopMatch()

	ada.joinLoopPractice("fr")
	bob.joinLoopPractice("de")

	adaMatch := nextOf(t, adaHears.matches, 10*time.Second, "the loop practice starts a few seconds after two countries sit")
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the loop match start")
	require.Equal(t, adaMatch.GetMatchId(), bobMatch.GetMatchId())
	assert.Equal(t, uint32(practiceProvince), adaMatch.GetProvinceId())
	assert.Len(t, adaMatch.GetOwners(), len(adaMatch.GetGround().GetCells()))
	assert.Len(t, adaMatch.GetHomes(), 2)
	assert.NotEqual(t, adaMatch.GetPilot(), bobMatch.GetPilot())

	go ada.steer(t.Context(), adaMatch.GetMatchId())
	go bob.steer(t.Context(), bobMatch.GetMatchId())
	require.Eventually(t, func() bool { return adaHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond,
		"the server applies the pilot's headings and acks them on its stream")

	over := nextOf(t, adaHears.overs, matchRound+10*time.Second, "the round ends at its time")
	require.Len(t, over.GetStandings(), 2)
	assert.ElementsMatch(t, []string{"fr", "de"},
		[]string{over.GetStandings()[0].GetCountryId(), over.GetStandings()[1].GetCountryId()})
	assert.Positive(t, adaHears.captured.Load(), "a pilot who flies circles closes loops")
}

type loopHeard struct {
	matches  chan *minigamesv1.LoopMatch
	overs    chan *minigamesv1.MatchOver
	acked    *atomic.Uint32
	captured *atomic.Int64
}

func (p *gamer) loopMatch() loopHeard {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	p.send(req.Header())
	stream, err := p.minigames().ListenForEvents(p.t.Context(), req)
	require.NoError(p.t, err)
	require.True(p.t, stream.Receive(), "the stream opens with a heartbeat: %v", stream.Err())

	heard := loopHeard{
		matches: make(chan *minigamesv1.LoopMatch, 4), overs: make(chan *minigamesv1.MatchOver, 4),
		acked: &atomic.Uint32{}, captured: &atomic.Int64{},
	}
	go func() {
		for stream.Receive() {
			switch event := stream.Msg().GetEvent().(type) {
			case *minigamesv1.MinigameEvent_LoopMatch:
				heard.matches <- event.LoopMatch
			case *minigamesv1.MinigameEvent_LoopTick:
				heard.acked.Store(max(heard.acked.Load(), event.LoopTick.GetAck()))
				for _, e := range event.LoopTick.GetEvents() {
					heard.captured.Add(int64(len(e.GetCapture().GetTiles())))
				}
			case *minigamesv1.MinigameEvent_MatchOver:
				heard.overs <- event.MatchOver
			default:
			}
		}
	}()
	return heard
}

func (p *gamer) joinLoopPractice(country string) {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.JoinPracticeRequest{CountryId: country, Game: minigamesv1.Game_GAME_LOOP})
	p.send(req.Header())
	_, err := p.minigames().JoinPractice(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) steer(ctx context.Context, match string) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var commands []*minigamesv1.LoopCommand
			for range 2 {
				seq++
				commands = append(commands, &minigamesv1.LoopCommand{Seq: seq, Want: math.Mod(float64(seq)/25, 2*math.Pi)})
			}
			req := connect.NewRequest(&minigamesv1.SendLoopInputsRequest{MatchId: match, Commands: commands})
			p.send(req.Header())
			_, _ = p.minigames().SendLoopInputs(ctx, req)
		}
	}
}
