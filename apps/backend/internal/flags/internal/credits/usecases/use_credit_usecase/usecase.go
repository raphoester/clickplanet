package use_credit_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// Time grants a credit's time to its target as a payment's, in the caller's transaction: a refusal keeps nothing.
type Time interface {
	GrantCredited(ctx context.Context, paid grants.Paid) error
}

type In struct {
	Account string
	Linked  bool
	Credit  string
	Target  grants.Target
}

const timeout = 5 * time.Second

func New(clock cptime.Clock, db cpatomic.Transactioner, store credits.Store, paidTime Time) *UseCase {
	return &UseCase{clock: clock, db: db, store: store, paidTime: paidTime}
}

type UseCase struct {
	clock    cptime.Clock
	db       cpatomic.Transactioner
	store    credits.Store
	paidTime Time
}

// Execute spends the account's credit on the target, once, in one transaction with the time it grants: a target the
// rules refuse leaves the credit held.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	account, err := submissions.FounderOf(in.Account, in.Linked)
	if err != nil {
		return err //nolint:wrapcheck // the rule names it.
	}
	id, err := credits.ParseCreditID(in.Credit)
	if err != nil {
		return err //nolint:wrapcheck // the parse names it.
	}
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		credit, err := u.store.Credit(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to read the credit: %w", err)
		}
		spent, paid, err := credit.Spent(account, in.Target, u.clock.Now())
		if err != nil {
			return err //nolint:wrapcheck // the credit names it.
		}
		if err := u.paidTime.GrantCredited(ctx, paid); err != nil {
			return err //nolint:wrapcheck // the grant names it.
		}
		if err := u.store.Save(ctx, spent); err != nil {
			return fmt.Errorf("failed to keep the credit used: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to use the credit %s: %w", id, err)
	}
	return nil
}
