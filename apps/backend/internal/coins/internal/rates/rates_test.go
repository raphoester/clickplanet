package rates_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
)

func TestEveryKindOfMissionHasOneCoinRate(t *testing.T) {
	read, err := rates.RatesOf(rates.Seeded())
	require.NoError(t, err)

	var kinds []rates.Kind
	for number, name := range missionsv1.MissionKind_name {
		if number == int32(missionsv1.MissionKind_MISSION_KIND_UNSPECIFIED) {
			continue
		}
		kind := rates.Kind(strings.ToLower(strings.TrimPrefix(name, "MISSION_KIND_")))
		kinds = append(kinds, kind)
		assert.Contains(t, read, kind, "coins.v1.MissionCoins has no field for %s", name)
	}
	assert.Len(t, read, len(kinds), "coins.v1.MissionCoins has a field no mission kind names")
}

func TestARateIsReadAsTheDocumentHoldsIt(t *testing.T) {
	read, err := rates.RatesOf(rates.Seeded())
	require.NoError(t, err)

	assert.Equal(t, rates.Rate{Coins: 10, Per: 1}, read["catch_boxes"])
	assert.Equal(t, rates.Rate{Coins: 0, Per: 1}, read["take_in"], "a kind that pays XP alone")
	assert.True(t, proto.Equal(rates.Seeded(), read.Snapshot()), "%v", read.Snapshot())
}

func TestAKindLeftOutOrAPerOfZeroCannotPlay(t *testing.T) {
	broken := rates.Seeded()
	broken.Missions.TakeIn = nil
	broken.Missions.BombIn.Per = proto.Uint32(0)

	_, err := rates.RatesOf(broken)

	require.ErrorIs(t, err, rates.ErrInvalidRates)
	assert.Contains(t, err.Error(), "missions.take_in.per is 0")
	assert.Contains(t, err.Error(), "missions.bomb_in.per is 0")
}

func TestARateFloorsOnTheGoals(t *testing.T) {
	assert.Equal(t, uint64(36), rates.Rate{Coins: 3, Per: 5}.Of(60))
	assert.Equal(t, uint64(4), rates.Rate{Coins: 3, Per: 2}.Of(3))
	assert.Zero(t, rates.Rate{Coins: 0, Per: 1}.Of(450))
}
