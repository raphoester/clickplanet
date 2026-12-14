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

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1/lobbiesv1connect"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
)

const (
	heldEach = 12
	bet      = 5
)

// Two pilots bet their own tiles on a battle over a region they both hold. One goes silent for 15 s and comes back;
// the round ends at 2:00, and the winner takes the loser's bet in one transfer.
func (s *testSuite) TestTwoPilotsBetTheirTilesOnABattleAndTheWinnerTakesTheBets() {
	t := s.T()
	s.game.openLobbiesToAnyone(t)
	rules := s.game.lobbyRules(t)
	assert.Zero(t, rules.GetOrganiserLevel(), "a page reads the rules in force, with no session")
	assert.Equal(t, uint32(1000), rules.GetStartDelayMs())
	ada := s.game.namedPlayer(t, "lobby-ada", "LobbyAda")
	bob := s.game.namedPlayer(t, "lobby-bob", "LobbyBob")

	board, province, inside := s.game.provinceOf(t, 2*heldEach)
	for _, tile := range inside[:heldEach] {
		ada.click(tile, "fr")
	}
	bobTiles := inside[len(inside)-heldEach:]
	for _, tile := range bobTiles {
		bob.click(tile, "de")
	}

	away, leave := context.WithCancel(t.Context())
	adaHears, bobHears := ada.battle(), bob.battleOn(away)
	lobby := ada.createLobby(province, 1, bet)
	bob.joinLobby(lobby)
	bob.setBet(lobby, &lobbiesv1.Bet{EpicentreTileId: bobTiles[0], Count: bet})
	ada.markReady(lobby)
	bob.markReady(lobby)
	ada.lockLobby(lobby)

	adaMatch := nextOf(t, adaHears.matches, 15*time.Second, "the battle starts a second after every bet is locked")
	bobMatch := nextOf(t, bobHears.matches, time.Second, "both pilots hear the match start")
	require.Equal(t, lobby, adaMatch.GetMatchId(), "the match is the lobby's")
	assert.Equal(t, province, adaMatch.GetProvinceId())

	go ada.fly(t.Context(), adaMatch.GetMatchId(), 0)
	go bob.fly(away, bobMatch.GetMatchId(), 0)
	require.Eventually(t, func() bool { return bobHears.acked.Load() > 30 }, 10*time.Second, 50*time.Millisecond)
	leave()

	time.Sleep(15 * time.Second)
	bobBack := bob.battle()
	again := nextOf(t, bobBack.matches, time.Second, "a pilot silent for 15 s still plays the lobby's battle")
	require.Equal(t, lobby, again.GetMatchId())
	go bob.fly(t.Context(), lobby, again.GetHeard())
	require.Eventually(t, func() bool { return bobBack.acked.Load() > again.GetHeard()+30 }, 10*time.Second,
		50*time.Millisecond, "the server flies bob's plane again")

	over := nextOf(t, adaHears.overs, 2*time.Minute, "the round ends at 2:00, with no forfeit")
	require.Len(t, over.GetStandings(), 2)
	winner := over.GetStandings()[0].GetCountryId()
	won, lost := ada, bob
	if winner == "de" {
		won, lost = bob, ada
	}

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Nil(c, ada.myLobby(c), "a finished lobby waits for no one")
	}, 10*time.Second, 100*time.Millisecond, "the reconciler reads the ranking and moves the bets")

	wonHeld := s.game.heldTilesOf(t, won.account(), inside[0])
	lostHeld := s.game.heldTilesOf(t, lost.account(), inside[0])
	assert.Equal(t, board, wonHeld.GetBoard())
	assert.Len(t, wonHeld.GetTileIds(), heldEach+bet, "the winner kept its own tiles and took the loser's bet")
	assert.Len(t, lostHeld.GetTileIds(), heldEach-bet)

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		history := ada.history()
		kinds := map[string]string{}
		for _, announcement := range history.GetAnnouncements() {
			kinds[announcement.GetKind()] = announcement.GetPayload()
		}
		require.Contains(c, kinds, "lobby", "the chat told the lobby opened")
		require.Contains(c, kinds, "lobby_battle", "the chat told the battle ended")
		var ended struct {
			Winner string `json:"winner"`
			Tiles  uint32 `json:"tiles"`
		}
		require.NoError(c, json.Unmarshal([]byte(kinds["lobby_battle"]), &ended))
		assert.Equal(c, winner, ended.Winner)
		assert.Equal(c, uint32(bet), ended.Tiles)
	}, 10*time.Second, 100*time.Millisecond)
}

// Any player organises, over any region it holds a tile of, and the battle starts a second after the lock.
func (s gameStack) openLobbiesToAnyone(t *testing.T) {
	t.Helper()

	_, err := s.schema(t, "lobbies").On(t.Context()).ExecContext(t.Context(), `
		UPDATE rules SET rules = rules || '{"organiserLevel": 0, "regionSharePercent": 0, "leastRegionTiles": 1,
			"startDelayMs": 1000}'
	`)
	require.NoError(t, err)
}

func (s gameStack) lobbyRules(t *testing.T) *lobbiesv1.Rules {
	t.Helper()

	res, err := lobbiesv1connect.NewLobbyServiceClient(http.DefaultClient, s.baseURL).
		GetLobbyRules(t.Context(), connect.NewRequest(&lobbiesv1.GetLobbyRulesRequest{}))
	require.NoError(t, err)
	return res.Msg.GetRules()
}

func (s gameStack) planetInside() planetv1connect.InternalServiceClient {
	return planetv1connect.NewInternalServiceClient(http.DefaultClient, s.internalURL)
}

// The board the world plays, its first province with at least that many tiles, and their ids in order.
func (s gameStack) provinceOf(t check, least int) (string, uint32, []uint32) {
	t.Helper()

	for province := uint32(1); ; province++ {
		holders, err := s.planetInside().GetProvinceHolders(t.Context(),
			connect.NewRequest(&planetv1.GetProvinceHoldersRequest{ProvinceId: province}))
		require.NoError(t, err, "no province of the board holds %d tiles", least)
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

func (p *gamer) lobbies() lobbiesv1connect.LobbyServiceClient {
	return lobbiesv1connect.NewLobbyServiceClient(http.DefaultClient, p.stack.baseURL)
}

func (p *gamer) joinLobby(lobby string) {
	p.t.Helper()

	req := connect.NewRequest(&lobbiesv1.JoinLobbyRequest{LobbyId: lobby})
	p.send(req.Header())
	_, err := p.lobbies().JoinLobby(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) setBet(lobby string, bet *lobbiesv1.Bet) {
	p.t.Helper()

	req := connect.NewRequest(&lobbiesv1.SetBetRequest{LobbyId: lobby, Bet: bet})
	p.send(req.Header())
	_, err := p.lobbies().SetBet(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) markReady(lobby string) {
	p.t.Helper()

	req := connect.NewRequest(&lobbiesv1.MarkReadyRequest{LobbyId: lobby})
	p.send(req.Header())
	_, err := p.lobbies().MarkReady(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) lockLobby(lobby string) {
	p.t.Helper()

	req := connect.NewRequest(&lobbiesv1.LockLobbyRequest{LobbyId: lobby})
	p.send(req.Header())
	_, err := p.lobbies().LockLobby(p.t.Context(), req)
	require.NoError(p.t, err)
}

func (p *gamer) createLobby(province, teamSize, count uint32) string {
	p.t.Helper()

	req := connect.NewRequest(&lobbiesv1.CreateLobbyRequest{ProvinceId: province, TeamSize: teamSize, Count: count})
	p.send(req.Header())
	res, err := p.lobbies().CreateLobby(p.t.Context(), req)
	require.NoError(p.t, err)
	return res.Msg.GetLobbyId()
}

func (p *gamer) myLobby(c *assert.CollectT) *lobbiesv1.Lobby {
	req := connect.NewRequest(&lobbiesv1.GetMyLobbyRequest{})
	p.send(req.Header())
	res, err := p.lobbies().GetMyLobby(p.t.Context(), req)
	require.NoError(c, err)
	return res.Msg.GetLobby()
}
