package rules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

func defaults() rules.Rules {
	return rules.Rules{
		Seats: 12, SeatsPerNation: 3, Length: 10 * time.Minute, Countdown: time.Minute, RematchCountdown: 20 * time.Second,
		ClicksPerSec: 4, ClickBurst: 8, Bots: rules.Normal, NearKm: 1500, CapitalShields: 10, Loot: rules.TheLoot(),
	}
}

func TestTheDefaultsPlayFourNations(t *testing.T) {
	require.NoError(t, defaults().Validate())
	assert.Equal(t, 4, defaults().Nations())
}

func TestSeatsThatDoNotSplitIntoNationsAreRefused(t *testing.T) {
	r := defaults()
	r.Seats = 10
	require.Error(t, r.Validate())

	r.Seats, r.SeatsPerNation = 3, 3
	require.Error(t, r.Validate())
}

func TestAnUnknownDifficultyIsRefused(t *testing.T) {
	r := defaults()
	r.Bots = "brutal"
	require.Error(t, r.Validate())
}

func TestAHarderBotClicksMoreOftenAttacksMoreAndAimsBetter(t *testing.T) {
	easy, err := rules.Easy.Play()
	require.NoError(t, err)
	hard, err := rules.Hard.Play()
	require.NoError(t, err)
	assert.Less(t, hard.Interval, easy.Interval)
	assert.Less(t, hard.NeutralShare, easy.NeutralShare)
	assert.Greater(t, hard.Aim, easy.Aim)
	assert.Greater(t, hard.LootShare, easy.LootShare)
}

func TestLootAndShieldsOutOfRangeAreRefused(t *testing.T) {
	for _, broken := range []func(r *rules.Rules){
		func(r *rules.Rules) { r.CapitalShields = -1 },
		func(r *rules.Rules) { r.CapitalShields = rules.MaxShields + 1 },
		func(r *rules.Rules) { r.Loot.BoxEvery = 0 },
		func(r *rules.Rules) { r.Loot.FrontShare = 1.5 },
		func(r *rules.Rules) { r.Loot.Weights = rules.Weights{} },
		func(r *rules.Rules) { r.Loot.Weights.Virus = -1 },
		func(r *rules.Rules) { r.Loot.SpreadRings = rules.MostRings + 1 },
		func(r *rules.Rules) { r.Loot.EncloseMaxTiles = 0 },
		func(r *rules.Rules) { r.Loot.VirusEvery = 0 },
		func(r *rules.Rules) { r.Loot.VirusInfections = 0 },
		func(r *rules.Rules) { r.Loot.BombRange = 0 },
		func(r *rules.Rules) { r.Loot.BombRings = 0 },
		func(r *rules.Rules) { r.Loot.BombsHeld = -1 },
	} {
		r := defaults()
		broken(&r)
		require.Error(t, r.Validate())
	}
}

func TestNoBoxPlaysNoLoot(t *testing.T) {
	r := defaults()
	r.Loot.BoxesMax, r.Loot.Weights = 0, rules.Weights{}
	require.NoError(t, r.Validate())
}

func TestARematchKeepsTheRulesWithItsOwnCountdown(t *testing.T) {
	r := defaults()

	rematch := r.Rematch()

	assert.Equal(t, 20*time.Second, rematch.Countdown)
	rematch.Countdown = r.Countdown
	assert.Equal(t, r, rematch)
}

func TestANegativeRematchCountdownIsRefused(t *testing.T) {
	r := defaults()
	r.RematchCountdown = -time.Second

	require.Error(t, r.Validate())
}

func TestEveryOfferedSettingPlaysValidRules(t *testing.T) {
	offer := rules.TheOffer()
	for _, length := range offer.Lengths {
		for _, plan := range offer.Plans {
			for _, bots := range offer.Difficulties {
				settings := rules.Settings{
					Length: length, Seats: plan.Seats, SeatsPerNation: plan.SeatsPerNation, Bots: bots,
				}
				require.NoError(t, offer.Allows(settings))
				require.NoError(t, defaults().With(settings).Validate())
			}
		}
	}
}

func TestTheDefaultsAreOffered(t *testing.T) {
	require.NoError(t, rules.TheOffer().Allows(defaults().Settings()))
}

func TestASettingOutsideTheOfferIsRefused(t *testing.T) {
	settings := defaults().Settings()
	settings.Length = 7 * time.Minute
	require.ErrorIs(t, rules.TheOffer().Allows(settings), rules.ErrNotOffered)

	settings = defaults().Settings()
	settings.Seats = 9
	require.ErrorIs(t, rules.TheOffer().Allows(settings), rules.ErrNotOffered)
}

func TestSettingsChangeOnlyTheirKnobs(t *testing.T) {
	changed := defaults().With(rules.Settings{
		Length: 5 * time.Minute, Seats: 6, SeatsPerNation: 2, Bots: rules.Hard,
	})

	want := defaults()
	want.Length, want.Seats, want.SeatsPerNation, want.Bots = 5*time.Minute, 6, 2, rules.Hard
	assert.Equal(t, want, changed)
}
