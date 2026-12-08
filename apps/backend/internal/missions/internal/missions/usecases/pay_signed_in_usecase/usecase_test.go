package pay_signed_in_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions/usecases/pay_signed_in_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type recordingPayroll struct {
	at   []time.Time
	open bool
}

func (p *recordingPayroll) Pay(ctx context.Context, _ missions.AccountID, at time.Time) error {
	p.at = append(p.at, at)
	p.open = (&cpatomic.FakeOutbox{}).Record(ctx) == nil
	return nil
}

func TestASignInPaysTheMissionsDoneInATransaction(t *testing.T) {
	now := time.Date(2026, 12, 2, 22, 0, 0, 0, time.UTC)
	payroll := &recordingPayroll{}

	require.NoError(t, pay_signed_in_usecase.New(cptime.NewFixedClock(now), cpatomic.FakeTransactioner{}, payroll).
		Execute(t.Context(), missions.AccountID{15: 1}))

	assert.Equal(t, []time.Time{now}, payroll.at)
	assert.True(t, payroll.open)
}
