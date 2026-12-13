package e2e_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1/minigamesv1connect"
)

const practiceProvince = 173

func (s *testSuite) TestTwoPilotsFlyAPracticeBattleToAStrictRanking() {
	t := s.T()
	ada := s.game.namedPlayer(t, "pilot-ada", "PilotAda")
	bob := s.game.namedPlayer(t, "pilot-bob", "PilotBob")
	adaHears, bobHears := ada.battle(), bob.battle()

	ada.joinPractice("fr")
	bob.joinPractice("de")

	adaMatch := nextOf(t, adaHears.matches, 10*time.Second, "the practice starts a second after two countries sit")
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the match start")
	require.Equal(t, adaMatch.GetMatchId(), bobMatch.GetMatchId())
	assert.Equal(t, uint32(practiceProvince), adaMatch.GetProvinceId())
	assert.NotEmpty(t, adaMatch.GetGround().GetCells(), "the ground is earth-2's Ohio, from planet")
	assert.NotEqual(t, adaMatch.GetPlane(), bobMatch.GetPlane())

	ctx, stopBob := context.WithCancel(t.Context())
	go bob.fly(ctx, bobMatch.GetMatchId())
	go ada.fly(t.Context(), adaMatch.GetMatchId())
	require.Eventually(t, func() bool { return bobHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond,
		"the server applies the pilot's commands and acks them on its stream")
	stopBob()

	over := nextOf(t, adaHears.overs, 20*time.Second, "a country silent for ten seconds forfeits, which ends a duel")
	require.Len(t, over.GetStandings(), 2)
	assert.Equal(t, "fr", over.GetStandings()[0].GetCountryId())
	assert.Equal(t, "de", over.GetStandings()[1].GetCountryId())
	assert.True(t, over.GetStandings()[1].GetForfeited())
}

type battleHeard struct {
	matches chan *minigamesv1.PlaneMatch
	overs   chan *minigamesv1.MatchOver
	acked   *atomic.Uint32
}

func (p *gamer) minigames() minigamesv1connect.MinigameServiceClient {
	return minigamesv1connect.NewMinigameServiceClient(http.DefaultClient, p.stack.baseURL)
}

func (p *gamer) battle() battleHeard {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	p.send(req.Header())
	stream, err := p.minigames().ListenForEvents(p.t.Context(), req)
	require.NoError(p.t, err)
	require.True(p.t, stream.Receive(), "the stream opens with a heartbeat: %v", stream.Err())

	heard := battleHeard{
		matches: make(chan *minigamesv1.PlaneMatch, 4), overs: make(chan *minigamesv1.MatchOver, 4), acked: &atomic.Uint32{},
	}
	go func() {
		for stream.Receive() {
			switch event := stream.Msg().GetEvent().(type) {
			case *minigamesv1.MinigameEvent_PlaneMatch:
				heard.matches <- event.PlaneMatch
			case *minigamesv1.MinigameEvent_PlaneTick:
				heard.acked.Store(max(heard.acked.Load(), event.PlaneTick.GetAck()))
			case *minigamesv1.MinigameEvent_MatchOver:
				heard.overs <- event.MatchOver
			case *minigamesv1.MinigameEvent_Practice, *minigamesv1.MinigameEvent_Heartbeat:
			}
		}
	}()
	return heard
}

func (p *gamer) joinPractice(country string) {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.JoinPracticeRequest{CountryId: country})
	p.send(req.Header())
	_, err := p.minigames().JoinPractice(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) fly(ctx context.Context, match string) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	seq := uint32(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var commands []*minigamesv1.PlaneCommand
			for range 2 {
				seq++
				commands = append(commands, &minigamesv1.PlaneCommand{
					Seq: seq, Steers: []float32{float32(seq%90) / 15}, Bombs: seq % 20 / 19,
				})
			}
			req := connect.NewRequest(&minigamesv1.SendInputsRequest{MatchId: match, Commands: commands})
			p.send(req.Header())
			_, _ = p.minigames().SendInputs(ctx, req)
		}
	}
}
