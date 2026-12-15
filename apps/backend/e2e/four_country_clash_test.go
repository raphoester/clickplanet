package e2e_test

import (
	"fmt"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
)

// QA's clash: four countries of two seats, bets of 150, 10, 40, 0, 30, 0, 35 and 12, and an Italian seat that bet
// nothing and never connects. The winning country's bets stay, the others' go to its seats, and no lock is left.
func (s *testSuite) TestAFourCountryClashWithASeatThatNeverConnectsSettles() {
	t := s.T()
	s.game.openClashesToAnyone(t)
	seats := []struct {
		country string
		bet     uint32
	}{{"fr", 150}, {"fr", 10}, {"de", 40}, {"de", 0}, {"it", 30}, {"it", 0}, {"br", 35}, {"br", 12}}
	const silent = 5
	total := 0
	for _, seat := range seats {
		total += int(seat.bet)
	}
	_, province, inside := s.game.provinceOf(t, total)

	players := make([]*gamer, len(seats))
	first := make([]uint32, len(seats))
	next := 0
	for i, seat := range seats {
		players[i] = s.game.namedPlayer(t, fmt.Sprintf("four-%d", i), fmt.Sprintf("FourSeat%d", i))
		if seat.bet == 0 {
			players[i].pledge(seat.country)
			continue
		}
		first[i] = inside[next]
		for _, tile := range inside[next : next+int(seat.bet)] {
			players[i].click(tile, seat.country)
		}
		next += int(seat.bet)
	}

	hears := make([]matchHeard, len(seats))
	for i, player := range players {
		if i != silent {
			hears[i] = player.planeMatch()
		}
	}
	clash := players[0].createClash(province, 2, seats[0].bet)
	for i, player := range players[1:] {
		player.joinClash(clash)
		if seats[i+1].bet > 0 {
			player.setBet(clash, &clashesv1.Bet{EpicentreTileId: first[i+1], Count: seats[i+1].bet})
		}
	}
	for _, player := range players {
		player.markReady(clash)
	}
	players[0].lockClash(clash)

	for i, player := range players {
		if i == silent {
			continue
		}
		match := nextOf(t, hears[i].matches, 30*time.Second, "every connected seat hears the match start")
		require.Equal(t, clash, match.GetMatchId())
		go player.fly(t.Context(), clash, 0)
	}

	over := nextOf(t, hears[0].overs, 3*time.Minute, "the round ends")
	require.Len(t, over.GetStandings(), 4)
	winner := over.GetStandings()[0].GetCountryId()
	t.Logf("ranking: %v", over.GetStandings())

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Nil(c, players[0].myClash(c), "the clash settles and ends")
	}, 30*time.Second, 100*time.Millisecond)

	won, kept := 0, uint32(0)
	for i, seat := range seats {
		held := len(s.game.heldTilesOf(t, players[i].account(), inside[0]).GetTileIds())
		if seat.country == winner {
			won += held
			kept += seat.bet
			continue
		}
		assert.Zero(t, held, "seat %d (%s) lost its whole bet", i, seat.country)
	}
	assert.Equal(t, total, won, "the winners hold their bets and every other bet")
	ended := players[silent].myEndedClashes()
	require.Len(t, ended, 1, "the seat that never connected reads the result")
	given := 0
	for _, award := range ended[0].GetAwards() {
		given += len(award.GetTileIds())
	}
	assert.Equal(t, total-int(kept), given)
}
