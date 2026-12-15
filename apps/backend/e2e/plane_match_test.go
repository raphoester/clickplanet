package e2e_test

import (
	"context"
	"math"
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

// The plane's test leaves for 15 s and flies again before the round ends.
const matchRound = 25 * time.Second

func (s *testSuite) TestTwoPilotsFlyAPracticeMatchToAStrictRanking() {
	t := s.T()
	ada := s.game.namedPlayer(t, "pilot-ada", "PilotAda")
	bob := s.game.namedPlayer(t, "pilot-bob", "PilotBob")
	away, leave := context.WithCancel(t.Context())
	adaHears, bobHears := ada.matchOn(away), bob.planeMatch()

	ada.joinPractice("fr")
	bob.joinPractice("de")

	adaMatch := nextOf(t, adaHears.matches, 10*time.Second, "the practice starts a second after two countries sit")
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the match start")
	require.Equal(t, adaMatch.GetMatchId(), bobMatch.GetMatchId())
	assert.Equal(t, uint32(practiceProvince), adaMatch.GetProvinceId())
	assert.NotEmpty(t, adaMatch.GetGround().GetCells(), "the ground is earth-2's Ohio, from planet")
	assert.NotEqual(t, adaMatch.GetPlane(), bobMatch.GetPlane())

	go bob.fly(t.Context(), bobMatch.GetMatchId(), 0)
	go ada.fly(away, adaMatch.GetMatchId(), 0)
	require.Eventually(t, func() bool { return adaHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond,
		"the server applies the pilot's commands and acks them on its stream")
	leave()

	time.Sleep(15 * time.Second)
	adaBack := ada.planeMatch()
	again := nextOf(t, adaBack.matches, time.Second, "a pilot who comes back hears the match it still plays")
	require.Equal(t, adaMatch.GetMatchId(), again.GetMatchId())
	assert.GreaterOrEqual(t, again.GetHeard(), adaHears.acked.Load())
	go ada.fly(t.Context(), adaMatch.GetMatchId(), again.GetHeard())
	require.Eventually(t, func() bool { return adaBack.acked.Load() > again.GetHeard()+30 }, 10*time.Second, 50*time.Millisecond,
		"the server flies the plane again on the commands of a pilot who came back")

	over := nextOf(t, adaBack.overs, matchRound, "the round ends at its time, with no forfeit")
	assert.GreaterOrEqual(t, adaBack.time(), matchRound.Seconds()-0.1)
	require.Len(t, over.GetStandings(), 2)
	assert.ElementsMatch(t, []string{"fr", "de"},
		[]string{over.GetStandings()[0].GetCountryId(), over.GetStandings()[1].GetCountryId()})
}

type matchHeard struct {
	matches chan *minigamesv1.PlaneMatch
	overs   chan *minigamesv1.MatchOver
	acked   *atomic.Uint32
	at      *atomic.Uint64
}

func (h matchHeard) time() float64 {
	return math.Float64frombits(h.at.Load())
}

func (p *gamer) minigames() minigamesv1connect.MinigameServiceClient {
	return minigamesv1connect.NewMinigameServiceClient(http.DefaultClient, p.stack.baseURL)
}

func (p *gamer) planeMatch() matchHeard {
	p.t.Helper()

	return p.matchOn(p.t.Context())
}

func (p *gamer) matchOn(ctx context.Context) matchHeard {
	p.t.Helper()

	req := connect.NewRequest(&minigamesv1.ListenForEventsRequest{})
	p.send(req.Header())
	stream, err := p.minigames().ListenForEvents(ctx, req)
	require.NoError(p.t, err)
	require.True(p.t, stream.Receive(), "the stream opens with a heartbeat: %v", stream.Err())

	heard := matchHeard{
		matches: make(chan *minigamesv1.PlaneMatch, 4), overs: make(chan *minigamesv1.MatchOver, 4), acked: &atomic.Uint32{},
		at: &atomic.Uint64{},
	}
	go func() {
		for stream.Receive() {
			switch event := stream.Msg().GetEvent().(type) {
			case *minigamesv1.MinigameEvent_PlaneMatch:
				heard.matches <- event.PlaneMatch
			case *minigamesv1.MinigameEvent_PlaneTick:
				heard.acked.Store(max(heard.acked.Load(), event.PlaneTick.GetAck()))
				heard.at.Store(math.Float64bits(event.PlaneTick.GetTime()))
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

func (p *gamer) fly(ctx context.Context, match string, heard uint32) {
	ticker := time.NewTicker(time.Second / 15)
	defer ticker.Stop()
	seq := heard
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
