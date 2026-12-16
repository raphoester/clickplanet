package e2e_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1/clashesv1connect"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	heldEach = 12
	bet      = 5
)

func (s *testSuite) TestClashesAndPractice() {
	t := s.T()
	s.game.openClashesToAnyone(t)

	// The clashes claim distinct provinces before t.Parallel. Only the rounds
	// run together, with their own players and streams on the shared stack.
	t.Run("a flag chase pays the team that held the flag longest", s.game.flagClash)
	t.Run("a four-country clash with a seat that never connects settles", s.game.fourCountryClash)
	t.Run("a guest watches a clash to its end", s.game.watchClash)
	t.Run("a loop clash pays the winner", s.game.loopClash)
	t.Run("two pilots bet their tiles and the winner takes the bets", s.game.planeClash)
	t.Run("a practice plane match ranks both pilots", s.game.planePractice)
	t.Run("a practice loop match ranks both pilots", s.game.loopPractice)
}

func (s gameStack) planeClash(t *testing.T) {
	rules := s.clashRules(t)
	assert.Zero(t, rules.GetOrganiserLevel(), "a page reads the rules in force, with no session")
	assert.Equal(t, uint32(1000), rules.GetStartDelayMs())
	ada := s.namedPlayerOnOwnNetwork(t, "clash-ada", "ClashAda")
	bob := s.namedPlayerOnOwnNetwork(t, "clash-bob", "ClashBob")
	cleo := s.namedPlayerOnOwnNetwork(t, "clash-cleo", "ClashCleo")

	board, province, inside := s.provinceOf(t, 2*heldEach)
	for _, tile := range inside[:heldEach] {
		ada.click(tile, "fr")
	}
	bobTiles := inside[len(inside)-heldEach:]
	for _, tile := range bobTiles {
		bob.click(tile, "de")
	}

	t.Parallel()
	away, leave := context.WithCancel(t.Context())
	adaHears, bobHears := ada.planeMatch(), bob.matchOn(away)
	clash := ada.createClash(minigamesv1.Game_GAME_PLANE, province, 1, bet)
	bob.joinClash(clash)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.NoError(c, ada.sayIn(clash, "fr", "gl"), "a seated player writes in the clash's room")
	}, 10*time.Second, 100*time.Millisecond)
	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(cleo.sayIn(clash, "fr", "hi")), "a player not seated only reads")
	bob.setBet(clash, &clashesv1.Bet{EpicentreTileId: bobTiles[0], Count: bet})
	ada.markReady(clash)
	bob.markReady(clash)
	ada.lockClash(clash)

	adaMatch := nextOf(t, adaHears.matches, 15*time.Second, "the clash starts a second after every bet is locked")
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the match start")
	require.Equal(t, clash, adaMatch.GetMatchId(), "the match is the clash's")
	assert.Equal(t, province, adaMatch.GetProvinceId())

	go ada.fly(t.Context(), adaMatch.GetMatchId(), 0)
	go bob.fly(away, bobMatch.GetMatchId(), 0)
	require.Eventually(t, func() bool { return bobHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond)
	leave()

	time.Sleep(15 * time.Second)
	bobBack := bob.planeMatch()
	again := nextOf(t, bobBack.matches, time.Second, "a pilot silent for 15 s still plays the clash")
	require.Equal(t, clash, again.GetMatchId())
	go bob.fly(t.Context(), clash, again.GetHeard())
	require.Eventually(t, func() bool { return bobBack.acked.Load() > again.GetHeard()+30 }, 10*time.Second,
		50*time.Millisecond, "the server flies bob's plane again")

	over := nextOf(t, adaHears.overs, matchRound, "the round ends at its time, with no forfeit")
	require.Len(t, over.GetStandings(), 2)
	winner := over.GetStandings()[0].GetCountryId()
	won, lost := ada, bob
	if winner == "de" {
		won, lost = bob, ada
	}

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Nil(c, ada.myClash(c), "a finished clash waits for no one")
	}, 10*time.Second, 100*time.Millisecond, "the reconciler reads the ranking and moves the bets")

	wonHeld := s.heldTilesOf(t, won.account(), inside[0])
	lostHeld := s.heldTilesOf(t, lost.account(), inside[0])
	assert.Equal(t, board, wonHeld.GetBoard())
	assert.Len(t, wonHeld.GetTileIds(), heldEach+bet, "the winner kept its own tiles and took the loser's bet")
	assert.Len(t, lostHeld.GetTileIds(), heldEach-bet)
	ended := bob.myEndedClashes()
	require.Len(t, ended, 1, "a player away at the end reads it")
	assert.Equal(t, clash, ended[0].GetClash().GetClashId())
	assert.Equal(t, winner, ended[0].GetRanking()[0])
	require.Len(t, ended[0].GetAwards(), 1)
	assert.Len(t, ended[0].GetAwards()[0].GetTileIds(), bet, "the tiles the winner took")
	bob.markResultSeen(clash)
	bob.markResultSeen(clash)
	assert.Empty(t, bob.myEndedClashes(), "a result seen is not answered again")
	assert.Len(t, ada.myEndedClashes(), 1, "each player sees its own")

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		var opened, finished bool
		for _, announcement := range ada.on(c).history().GetAnnouncements() {
			kind := announcement.GetKind()
			if kind != "clash_opened" && kind != "clash_ended" {
				continue
			}
			var line struct {
				Board    string `json:"board"`
				Province uint32 `json:"province"`
				Clash    string `json:"clash"`
				Winner   string `json:"winner"`
				Tiles    uint32 `json:"tiles"`
			}
			require.NoError(c, json.Unmarshal([]byte(announcement.GetPayload()), &line))
			if line.Board != board || line.Province != province {
				continue
			}
			if kind == "clash_opened" {
				opened = true
				assert.Equal(c, clash, line.Clash)
			} else {
				finished = true
				assert.Equal(c, winner, line.Winner)
				assert.Equal(c, uint32(bet), line.Tiles)
			}
		}
		assert.True(c, opened, "the chat told the clash opened")
		assert.True(c, finished, "the chat told the clash ended")
	}, 10*time.Second, 100*time.Millisecond)

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		facts := cpcolls.NewSet[string]()
		var said bool
		for _, announcement := range cleo.roomHistory(c, clash).GetAnnouncements() {
			var fact struct {
				Fact string `json:"fact"`
			}
			assert.NoError(c, json.Unmarshal([]byte(announcement.GetPayload()), &fact))
			facts.Add(fact.Fact)
		}
		for _, message := range cleo.roomHistory(c, clash).GetMessages() {
			said = said || message.GetText() == "gl"
		}
		assert.True(c, said, "anyone signed in reads the room")
		for _, fact := range []string{"joined", "locked", "won"} {
			assert.True(c, facts.Contains(fact), "the room tells %s", fact)
		}
		assert.Equal(c, connect.CodeFailedPrecondition, connect.CodeOf(ada.sayIn(clash, "fr", "gg")), "the room is read-only after the end")
	}, 10*time.Second, 100*time.Millisecond)
}

func (s gameStack) openClashesToAnyone(t *testing.T) {
	t.Helper()

	_, err := s.schema(t, "clashes").On(t.Context()).ExecContext(t.Context(), `
		UPDATE rules SET rules = rules || '{"organiserLevel": 0, "regionSharePercent": 0, "leastRegionTiles": 1,
			"startDelayMs": 1000}'
	`)
	require.NoError(t, err)
}

func (s gameStack) clashRules(t *testing.T) *clashesv1.Rules {
	t.Helper()

	res, err := clashesv1connect.NewClashServiceClient(http.DefaultClient, s.baseURL).
		GetClashRules(t.Context(), connect.NewRequest(&clashesv1.GetClashRulesRequest{}))
	require.NoError(t, err)
	return res.Msg.GetRules()
}

func (s gameStack) planetInside() planetv1connect.InternalServiceClient {
	return planetv1connect.NewInternalServiceClient(http.DefaultClient, s.internalURL)
}

func (s gameStack) provinceOf(t check, least int) (string, uint32, []uint32) {
	t.Helper()

	for province := uint32(1); ; province++ {
		holders, err := s.planetInside().GetProvinceHolders(t.Context(),
			connect.NewRequest(&planetv1.GetProvinceHoldersRequest{ProvinceId: province}))
		require.NoError(t, err, "no province of the board holds %d tiles that no one holds", least)
		if len(holders.Msg.GetHolders()) > 0 {
			continue
		}
		board := holders.Msg.GetBoard()
		ground, err := s.planetInside().GetProvinceGround(t.Context(),
			connect.NewRequest(&planetv1.GetProvinceGroundRequest{Board: board, ProvinceId: province}))
		require.NoError(t, err)

		var inside []uint32
		for _, tile := range ground.Msg.GetTiles() {
			if tile.GetInside() {
				inside = append(inside, tile.GetTileId())
			}
		}
		if len(inside) >= least {
			slices.Sort(inside)
			return board, province, inside
		}
	}
}

func (s gameStack) heldTilesOf(t check, account string, near uint32) *planetv1.GetHeldTilesOfResponse {
	t.Helper()

	res, err := s.planetInside().GetHeldTilesOf(t.Context(),
		connect.NewRequest(&planetv1.GetHeldTilesOfRequest{HolderAccountId: account, NearTileId: near}))
	require.NoError(t, err)
	return res.Msg
}

func (p *gamer) clashes() clashesv1connect.ClashServiceClient {
	return clashesv1connect.NewClashServiceClient(http.DefaultClient, p.stack.baseURL)
}

func (p *gamer) joinClash(clash string) {
	p.t.Helper()

	req := connect.NewRequest(&clashesv1.JoinClashRequest{ClashId: clash})
	p.send(req.Header())
	_, err := p.clashes().JoinClash(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) setBet(clash string, bet *clashesv1.Bet) {
	p.t.Helper()

	req := connect.NewRequest(&clashesv1.SetBetRequest{ClashId: clash, Bet: bet})
	p.send(req.Header())
	_, err := p.clashes().SetBet(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) markReady(clash string) {
	p.t.Helper()

	req := connect.NewRequest(&clashesv1.MarkReadyRequest{ClashId: clash})
	p.send(req.Header())
	_, err := p.clashes().MarkReady(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) lockClash(clash string) {
	p.t.Helper()

	req := connect.NewRequest(&clashesv1.LockClashRequest{ClashId: clash})
	p.send(req.Header())
	_, err := p.clashes().LockClash(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) createClash(game minigamesv1.Game, province, teamSize, count uint32) string {
	p.t.Helper()

	req := connect.NewRequest(&clashesv1.CreateClashRequest{ProvinceId: province, Game: game, TeamSize: teamSize, Count: count})
	p.send(req.Header())
	res, err := p.clashes().CreateClash(p.t.Context(), req)
	require.NoError(p.t, err)
	return res.Msg.GetClashId()
}

func (p *gamer) myEndedClashes() []*clashesv1.EndedClash {
	req := connect.NewRequest(&clashesv1.ListMyEndedClashesRequest{})
	p.send(req.Header())
	res, err := p.clashes().ListMyEndedClashes(p.t.Context(), req)
	require.NoError(p.t, err)
	return res.Msg.GetClashes()
}

func (p *gamer) markResultSeen(clash string) {
	req := connect.NewRequest(&clashesv1.MarkResultSeenRequest{ClashId: clash})
	p.send(req.Header())
	_, err := p.clashes().MarkResultSeen(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) myClash(c *assert.CollectT) *clashesv1.Clash {
	req := connect.NewRequest(&clashesv1.GetMyClashRequest{})
	p.send(req.Header())
	res, err := p.clashes().GetMyClash(p.t.Context(), req)
	require.NoError(c, err)
	return res.Msg.GetClash()
}

func (p *gamer) sayIn(clash string, country string, text string) error {
	req := connect.NewRequest(&chatv1.SendMessageRequest{ClashRoom: clash, CountryId: country, Body: &chatv1.SendMessageRequest_Text{Text: text}})
	p.send(req.Header())
	_, err := p.chat().SendMessage(p.t.Context(), req)
	return err //nolint:wrapcheck // the test reads its code.
}

func (p *gamer) roomHistory(c *assert.CollectT, clash string) *chatv1.GetHistoryResponse {
	req := connect.NewRequest(&chatv1.GetHistoryRequest{ClashRoom: clash})
	p.send(req.Header())
	res, err := p.chat().GetHistory(p.t.Context(), req)
	if !assert.NoError(c, err) {
		return &chatv1.GetHistoryResponse{}
	}
	return res.Msg
}
