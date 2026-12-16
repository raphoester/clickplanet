package e2e_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
)

func (s *testSuite) TestTheOrganiserChangesTheGameAndTeamSizeUntilTheLock() {
	t := s.T()
	s.game.openClashesToAnyone(t)
	ada := s.game.namedPlayerOnOwnNetwork(t, "change-ada", "ChangeAda")
	bob := s.game.namedPlayerOnOwnNetwork(t, "change-bob", "ChangeBob")
	_, province, inside := s.game.provinceOf(t, 2*heldEach)
	for _, tile := range inside[:heldEach] {
		ada.click(tile, "fr")
	}
	for _, tile := range inside[len(inside)-heldEach:] {
		bob.click(tile, "de")
	}
	clash := ada.createClash(minigamesv1.Game_GAME_PLANE, province, 2, 0)
	bob.joinClash(clash)
	bob.markReady(clash)

	require.NoError(t, ada.changeClash(clash, minigamesv1.Game_GAME_LOOP, 3))

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		changed := bob.myClash(c)
		assert.Equal(c, minigamesv1.Game_GAME_LOOP, changed.GetGame())
		assert.Equal(c, uint32(3), changed.GetTeamSize())
		for _, player := range changed.GetPlayers() {
			assert.False(c, player.GetReady(), "a change clears every ready mark")
		}
	}, 5*time.Second, 50*time.Millisecond)

	bob.markReady(clash)
	require.NoError(t, ada.changeClash(clash, minigamesv1.Game_GAME_FLAG, 3))

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		changed := bob.myClash(c)
		assert.Equal(c, minigamesv1.Game_GAME_FLAG, changed.GetGame())
		for _, player := range changed.GetPlayers() {
			assert.False(c, player.GetReady(), "a change to Flag Chase clears every ready mark")
		}
	}, 5*time.Second, 50*time.Millisecond)

	require.NoError(t, ada.changeClash(clash, minigamesv1.Game_GAME_PLANE, 1))
	ada.markReady(clash)
	bob.markReady(clash)
	ada.lockClash(clash)

	assert.Equal(t, clashesv1.ClashRefusalReason_CLASH_REFUSAL_REASON_NOT_OPEN,
		refusalReasonOf(t, ada.changeClash(clash, minigamesv1.Game_GAME_LOOP, 1)), "nothing changes once the clash locks")
}

func (p *gamer) changeClash(clash string, game minigamesv1.Game, teamSize uint32) error {
	req := connect.NewRequest(&clashesv1.ChangeClashRequest{ClashId: clash, Game: game, TeamSize: teamSize})
	p.send(req.Header())
	_, err := p.clashes().ChangeClash(p.t.Context(), req)
	return err //nolint:wrapcheck // the test reads the refusal.
}

func refusalReasonOf(t *testing.T, err error) clashesv1.ClashRefusalReason {
	t.Helper()
	var refused *connect.Error
	require.ErrorAs(t, err, &refused)
	require.Len(t, refused.Details(), 1)
	detail, err := refused.Details()[0].Value()
	require.NoError(t, err)
	refusal, ok := detail.(*clashesv1.ClashRefusal)
	require.True(t, ok)
	return refusal.GetReason()
}
