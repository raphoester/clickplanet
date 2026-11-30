package fronts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/fronts"
)

var (
	ada = accounts.AccountID{15: 1}
	at  = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func tilesAfter(t *testing.T, changes ...fronts.Change) map[fronts.Country]fronts.Tiles {
	t.Helper()

	front := fronts.NewFront(ada)
	for _, change := range changes {
		changed, err := change.Of(front)
		require.NoError(t, err)
		front = changed
	}
	return front.TakeSnapshot().Tiles
}

func TestATakeCountsForItsFlagAndAgainstEachOtherFlagItWasTakenFrom(t *testing.T) {
	tiles := tilesAfter(t, fronts.Counting(fronts.Taken{
		Part: fronts.Part{Position: 7}, At: at,
		Takes: fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 3, fronts.Nobody: 2, "fr": 1, "it": 1}},
	}))

	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {For: 7}, "de": {Against: 3}, "it": {Against: 1}}, tiles,
		"a tile nobody held, or one the flag held, is taken from nobody")
}

func TestTheSameTakesToldTwiceOrInTheOtherOrderCountTheSame(t *testing.T) {
	first := fronts.Taken{Part: fronts.Part{Position: 7}, At: at, Takes: fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 1}}}
	second := fronts.Taken{Part: fronts.Part{Position: 9}, At: at.Add(time.Second), Takes: fronts.Takes{Flag: "it", From: map[fronts.Country]uint32{"fr": 2}}}
	forgotten := fronts.Forgotten{Position: 7, Takes: first.Takes}

	inOrder := tilesAfter(t, fronts.Counting(first, second), fronts.Forgetting(forgotten))

	assert.Equal(t, inOrder, tilesAfter(t, fronts.Forgetting(forgotten), fronts.Counting(second, first)))
	assert.Equal(t, inOrder, tilesAfter(t, fronts.Counting(second, second, first), fronts.Forgetting(forgotten, forgotten), fronts.Counting(first)))
	assert.Equal(t, map[fronts.Country]fronts.Tiles{"fr": {Against: 2}, "de": {}, "it": {For: 2}}, inOrder)
}

func TestTheLedgerReadsAFrontNoFactToldToTheEndAndAnotherBeforeTheFirstTakeHeard(t *testing.T) {
	front := fronts.NewFront(ada)
	assert.True(t, front.Unfilled())
	assert.Equal(t, fronts.Bound{End: true}, front.Bound())

	front, err := fronts.Counting(
		fronts.Taken{Part: fronts.Part{Position: 9}, At: at, Takes: fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 1}}},
		fronts.Taken{Part: fronts.Part{Position: 7}, At: at, Takes: fronts.Takes{Flag: "fr", From: map[fronts.Country]uint32{"de": 1}}},
	).Of(front)
	require.NoError(t, err)
	assert.Equal(t, fronts.Bound{Before: 7}, front.Bound())

	front, err = fronts.Filling(7, []fronts.Takes{}, []fronts.Forgotten{}).Of(front)
	require.NoError(t, err)
	assert.False(t, front.Unfilled())
}
