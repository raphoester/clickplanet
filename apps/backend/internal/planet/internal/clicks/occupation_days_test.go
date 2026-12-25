package clicks_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

func TestOccupationDaysTellEachAccountOncePerUTCDay(t *testing.T) {
	ana, ben := cpsession.AccountID(uuid.New()), cpsession.AccountID(uuid.New())
	evening := time.Date(2026, 12, 24, 23, 59, 59, 0, time.UTC)
	var days clicks.OccupationDays

	days.Add(ana, evening.Add(-time.Hour))
	days.Add(ana, evening)
	days.Add(cpsession.NoAccount, evening)
	days.Add(ana, evening.Add(2*time.Second))
	first := days.Drain()
	assert.Equal(t, []clicks.DayPlayed{{Account: ana, At: evening.Add(-time.Hour)}, {Account: ana, At: evening.Add(2 * time.Second)}}, first)
	assert.Empty(t, days.Drain())

	days.Add(ben, evening)
	days.Retry(first)
	days.Forget(ben)
	assert.Equal(t, first, days.Drain(), "a failed flush tells its days again, without the account forgotten")
}
