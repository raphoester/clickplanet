package pay_signed_in_usecase

import (
	"context"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Payroll interface {
	Pay(ctx context.Context, account missions.AccountID, at time.Time) error
}

func New(clock cptime.Clock, transactioner cpatomic.Transactioner, payroll Payroll) *UseCase {
	return &UseCase{clock: clock, transactioner: transactioner, payroll: payroll}
}

type UseCase struct {
	clock         cptime.Clock
	transactioner cpatomic.Transactioner
	payroll       Payroll
}

func (u *UseCase) Execute(ctx context.Context, account missions.AccountID) error {
	return u.transactioner.InTx(ctx, func(ctx context.Context) error { //nolint:wrapcheck // the payroll named it.
		return u.payroll.Pay(ctx, account, u.clock.Now())
	})
}
