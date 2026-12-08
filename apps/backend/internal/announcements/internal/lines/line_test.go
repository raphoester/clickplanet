package lines_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/announcements/internal/lines"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
)

func payloadOf(t *testing.T, told func(time.Time) (lines.Line, error)) string {
	t.Helper()

	announcement, err := told(at)
	require.NoError(t, err)
	return string(announcement.Payload())
}

func TestCountriesTiedOnThePodiumAreAllNamed(t *testing.T) {
	round := lines.DayOf(0, 23).Placed([]lines.Place{
		lines.PlaceOf("fr", 1, 75),
		lines.PlaceOf("de", 2, 54),
		lines.PlaceOf("it", 2, 54),
		lines.PlaceOf("es", 4, 36),
	})

	assert.JSONEq(t, `{"number":23,"podium":[
		{"country":"fr","rank":1,"points":75},
		{"country":"de","rank":2,"points":54},
		{"country":"it","rank":2,"points":54}
	]}`, payloadOf(t, round.Line))
}

func TestARoundNobodyHeldGroundInHasAnEmptyPodium(t *testing.T) {
	assert.JSONEq(t, `{"number":1,"podium":[]}`, payloadOf(t, lines.DayOf(0, 1).Placed(nil).Line))
}

var at = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)

func TestCountriesLevelAtTheTopAreChampionsTogether(t *testing.T) {
	announcement, err := lines.ChampionOf(2, []lines.Place{
		lines.PlaceOf("de", 1, 100),
		lines.PlaceOf("fr", 1, 100),
		lines.PlaceOf("it", 3, 40),
	}).Line(at)

	require.NoError(t, err)
	assert.JSONEq(t, `{"season":2,"countries":["de","fr"]}`, string(announcement.Payload()))
}

func TestAChampionIsAnnouncedUnderItsSeasonsID(t *testing.T) {
	first, err := lines.ChampionOf(0, []lines.Place{lines.PlaceOf("de", 1, 118)}).Line(at)
	require.NoError(t, err)
	again, err := lines.ChampionOf(0, []lines.Place{lines.PlaceOf("fr", 1, 97)}).Line(at.Add(time.Hour))
	require.NoError(t, err)
	next, err := lines.ChampionOf(1, []lines.Place{lines.PlaceOf("de", 1, 118)}).Line(at)
	require.NoError(t, err)

	assert.Equal(t, first.ID(), again.ID())
	assert.NotEqual(t, first.ID(), next.ID())
}

func TestAFactIsAnnouncedUnderAnIDOfItsOwn(t *testing.T) {
	ids := map[lines.LineID]string{}
	for name, told := range map[string]func(time.Time) (lines.Line, error){
		"bomb 7":         lines.BombOf(7, "le professeur", "fr", "de", 7, 42, 3, []string{}, 0).Line,
		"bomb 8":         lines.BombOf(8, "le professeur", "fr", "de", 7, 42, 3, []string{}, 0).Line,
		"tsunami 7":      lines.TsunamiOf(7, "fr", []string{"es"}).Line,
		"fortify 7":      lines.FortifyOf(7, "fr", "is", 3, 0, 60, cpboards.Earth1()).Line,
		"knock-out 7":    lines.KnockOutOf(7, "fr", "de").Line,
		"day 5":          lines.DayOf(0, 5).Line,
		"day 5 of 1":     lines.DayOf(1, 5).Line,
		"battle 5":       lines.BattleOf(0, 5, false, 2).Line,
		"champion of 0":  lines.ChampionOf(0, nil).Line,
		"flag mission":   lines.FlagMissionOf("f1", "fr", 6).Line,
		"flag mission 2": lines.FlagMissionOf("f2", "fr", 6).Line,
	} {
		first, err := told(at)
		require.NoError(t, err)
		again, err := told(at.Add(time.Hour))
		require.NoError(t, err)

		assert.Equal(t, first.ID(), again.ID(), "%s told twice", name)
		ids[first.ID()] += name
	}

	assert.Len(t, ids, 11, "each fact has an id no other fact has")
}

func TestABombThatRaisedAWaveTellsTheBlastThenTheWave(t *testing.T) {
	told, err := lines.BombOf(7, "le professeur", "fr", "", 0, 0, 40, []string{"es", "ma"}, 24_000_000_000).
		Lines(at)
	require.NoError(t, err)

	require.Len(t, told, 2)
	assert.Equal(t, lines.KindBomb, told[0].Kind())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","cleared":40,"fish":24000000000}`, string(told[0].Payload()),
		"the blast fried the fish")
	assert.Equal(t, lines.KindTsunami, told[1].Kind())
	assert.JSONEq(t, `{"country":"fr","grounds":["es","ma"]}`, string(told[1].Payload()))
	assert.True(t, told[1].At().After(told[0].At()), "a read shows the blast first")
	assert.Empty(t, told[1].FlagRoom())

	splash, err := lines.BombOf(8, "le professeur", "fr", "", 0, 0, 0, []string{}, 24_000_000_000).Lines(at)
	require.NoError(t, err)
	assert.Len(t, splash, 1, "no wave, no second line")
}

func TestAFlagMissionIsToldInItsFlagsRoomAndTheWorld(t *testing.T) {
	announcement, err := lines.FlagMissionOf("f1", "fr", 6).Line(at)
	require.NoError(t, err)

	assert.Equal(t, lines.KindFlagMission, announcement.Kind())
	assert.Equal(t, "fr", announcement.FlagRoom())
}

func TestEveryOtherLineIsTheWorldsAlone(t *testing.T) {
	announcement, err := lines.BombOf(7, "le professeur", "fr", "de", 7, 42, 3, []string{}, 0).Line(at)
	require.NoError(t, err)

	assert.Empty(t, announcement.FlagRoom(), "a bomb by France is not France's room's news")
}

func TestARallyIsToldInItsFlagsRoomNamingTheCallerAndTheLandmass(t *testing.T) {
	rally, err := lines.RallyIDOf("00000000-0000-7000-8000-000000000001")
	require.NoError(t, err)

	announcement, err := lines.RallyOf(rally, "le professeur", "fr", "au", 420).Line(at)
	require.NoError(t, err)
	again, err := lines.RallyOf(rally, "le professeur", "fr", "au", 420).Line(at.Add(time.Second))
	require.NoError(t, err)

	assert.Equal(t, lines.KindRally, announcement.Kind())
	assert.Equal(t, "fr", announcement.FlagRoom())
	assert.JSONEq(t, `{"name":"le professeur","country":"fr","ground":"au","landmass":420}`, string(announcement.Payload()))
	assert.Equal(t, announcement.ID(), again.ID(), "a rally told twice is one line")

	_, err = lines.RallyIDOf("")
	require.ErrorIs(t, err, lines.ErrNoRally)
}
