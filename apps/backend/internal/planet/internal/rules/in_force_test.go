package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestAReaderReadsItsPartOfTheSetEnforcedLast(t *testing.T) {
	inForce := cprules.NewInForce[*planetv1.Rules](cptime.SystemClock{})
	throttle := cprules.Reader(inForce, clicks.ThrottlePart)
	toll := cprules.Reader(inForce, clicks.TollPart)
	wallet := cprules.Reader(inForce, charges.Part)

	for _, kept := range []cprules.Snapshot[*planetv1.Rules]{rules.Seeded(), rush()} {
		inForce.Enforce(restored(t, kept))
	}

	assert.Equal(t, cprules.SetName("rush"), inForce.Name())
	assert.InDelta(t, 3.0, throttle().Tempo, 1e-9)
	assert.Len(t, toll(), 3)
	assert.Equal(t, 30, wallet().Spread.Clicks)
	assert.Equal(t, []uint32{33, 37, 41}, wallet().StorageLimits(charges.KindSpreadClicks))
}

func TestABattleOverridesOnlyTheStoragePercentagesItSets(t *testing.T) {
	battle := rush()
	battle.Rules.Charges.Spread.Storage = &planetv1.StorageRules{LevelOneBps: proto.Uint32(0), LevelTwoBps: proto.Uint32(1000)}
	current := charges.Part.Of(restored(t, battle))
	assert.Equal(t, []uint32{30, 33, 41}, current.StorageLimits(charges.KindSpreadClicks))
	battle.Rules.Charges.Spread.Storage = &planetv1.StorageRules{
		LevelOneBps: proto.Uint32(0), LevelTwoBps: proto.Uint32(0), LevelThreeBps: proto.Uint32(0),
	}
	current = charges.Part.Of(restored(t, battle))
	assert.Equal(t, []uint32{30, 30, 30}, current.StorageLimits(charges.KindSpreadClicks))
}
