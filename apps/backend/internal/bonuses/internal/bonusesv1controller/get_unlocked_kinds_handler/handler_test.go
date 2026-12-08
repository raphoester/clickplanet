package get_unlocked_kinds_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/get_unlocked_kinds_handler"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type unlocks map[bonuses.Account]bonuses.Unlocked

func (u unlocks) Unlocked(_ context.Context, account bonuses.Account) (bonuses.Unlocked, error) {
	return u[account], nil
}

func rules(on bool) func() bonuses.Rules {
	return func() bonuses.Rules {
		return bonuses.Rules{Gates: bonuses.GateRules{On: on, Open: map[bonuses.Kind]bool{bonuses.KindRefill: true}}}
	}
}

func kindsOf(t *testing.T, kept unlocks, on bool) []planetv1.BonusKind {
	t.Helper()

	res, err := get_unlocked_kinds_handler.New(kept, rules(on)).GetUnlockedKinds(t.Context(),
		connect.NewRequest(&bonusesv1.GetUnlockedKindsRequest{AccountId: ada}))
	require.NoError(t, err)
	return res.Msg.GetKinds()
}

func TestAnAccountHasTheOpenKindsAndTheOnesProgressionUnlockedWhateverTheGates(t *testing.T) {
	kept := unlocks{ada: {bonuses.KindBomb}}

	for _, on := range []bool{true, false} {
		assert.ElementsMatch(t, []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_REFILL, planetv1.BonusKind_BONUS_KIND_BOMB},
			kindsOf(t, kept, on), "gates on: %v", on)
	}
}

func TestAGuestHasTheOpenKindsAlone(t *testing.T) {
	assert.Equal(t, []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_REFILL}, kindsOf(t, unlocks{}, true))
}

func TestABadIDIsInvalid(t *testing.T) {
	_, err := get_unlocked_kinds_handler.New(unlocks{}, rules(true)).GetUnlockedKinds(t.Context(),
		connect.NewRequest(&bonusesv1.GetUnlockedKindsRequest{AccountId: "nope"}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
