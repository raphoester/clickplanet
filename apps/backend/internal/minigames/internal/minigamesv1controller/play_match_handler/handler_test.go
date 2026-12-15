package play_match_handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	minigamesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/minigames/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

func TestBookedGamesIncludeFlagChaseAndStillRequireAnExplicitGame(t *testing.T) {
	for game, want := range map[minigamesv1.Game]records.Kind{
		minigamesv1.Game_GAME_PLANE: records.Planes,
		minigamesv1.Game_GAME_LOOP:  records.Loops,
		minigamesv1.Game_GAME_FLAG:  records.Flags,
	} {
		got, err := kindOf(game)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
	for _, game := range []minigamesv1.Game{minigamesv1.Game_GAME_UNSPECIFIED, 99} {
		_, err := kindOf(game)
		require.ErrorIs(t, err, ErrNoGame)
	}
}
