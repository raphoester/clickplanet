package played_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/played"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

func TestTheLatestDecisionHolds(t *testing.T) {
	ada := wallets.AccountID(uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"))
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	eight, changed := played.None(ada).Decided(8, at)
	assert.True(t, changed)
	_, changed = eight.Decided(7, at.Add(-time.Hour))
	assert.False(t, changed, "told late")
	_, changed = eight.Decided(8, at)
	assert.False(t, changed, "told twice")
	nine, changed := eight.Decided(9, at.Add(24*time.Hour))
	assert.True(t, changed)
	assert.Equal(t, played.Snapshot{Account: ada, Days: 9, DecidedAt: at.Add(24 * time.Hour)}, nine.TakeSnapshot())
}
