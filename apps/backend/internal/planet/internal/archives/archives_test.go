package archives_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/resets"
)

func TestAFileHoldsTwoHundredThousandPositionsAndNoneOfTheBound(t *testing.T) {
	assert.Equal(t, ledger.Span{From: 7, Before: 200_007}, archives.Next(7, 9_000_000))
	assert.Equal(t, ledger.Span{From: 8_900_000, Before: 9_000_000}, archives.Next(8_900_000, 9_000_000))
}

func TestAnOrderWaitsForTheLedgersHeadToPassItsReset(t *testing.T) {
	reset := resets.Reset{ID: "season-2", At: time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)}
	now := reset.At.Add(80 * time.Hour)

	_, err := archives.Ordered(reset, 9_000_000, 8_999_999, now)
	require.ErrorIs(t, err, archives.ErrTooRecent)
	order, err := archives.Ordered(reset, 9_000_000, 9_000_000, now)
	require.NoError(t, err)

	assert.Equal(t, archives.Order{Reset: "season-2", Before: 9_000_000, At: now}, order)
}
