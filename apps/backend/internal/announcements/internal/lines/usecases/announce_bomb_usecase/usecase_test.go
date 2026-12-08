package announce_bomb_usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines/usecases/announce_bomb_usecase"
)

var (
	at        = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	professor = lines.AccountID{15: 1}
)

type fakeNames struct{ err error }

func (f fakeNames) Name(context.Context, lines.AccountID) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "le professeur", nil
}

func TestABombAtSeaIsToldInTheWorldWithItsDroppersNameAndTheFishItFriedThenItsWave(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := announce_bomb_usecase.New(fakeNames{}, poster).Execute(t.Context(),
		announce_bomb_usecase.In{
			Position: 7, Account: professor, Country: "fr", Cleared: 40, Grounds: []string{"es", "ma"}, Fish: 412_000_000_000,
			At: at,
		})

	require.NoError(t, err)
	kept := poster.Posted()
	require.Len(t, kept, 2)
	assert.Equal(t, lines.KindBomb, kept[0].Kind())
	assert.Empty(t, kept[0].FlagRoom())
	assert.Equal(t, at, kept[0].At())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","cleared":40,"fish":412000000000}`, string(kept[0].Payload()))
	assert.Equal(t, lines.KindTsunami, kept[1].Kind())
	assert.JSONEq(t, `{"country":"fr","grounds":["es","ma"]}`, string(kept[1].Payload()))
}

func TestABombNobodyCanNameIsNotTold(t *testing.T) {
	poster := &lines.RecordedPoster{}

	err := announce_bomb_usecase.New(fakeNames{err: errors.New("player down")}, poster).
		Execute(t.Context(), announce_bomb_usecase.In{Position: 7, Account: professor, Country: "fr", At: at})

	require.Error(t, err, "the bus tries it again")
	assert.Empty(t, poster.Posted())
}
