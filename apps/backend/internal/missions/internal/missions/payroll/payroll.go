package payroll

import (
	"context"
	"fmt"
	"time"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Store interface {
	Slate(ctx context.Context, account missions.AccountID, since time.Time) (missions.Slate, error)
	ChangeSlate(ctx context.Context, account missions.AccountID, since time.Time, change func(missions.Slate) missions.Slate) error
	PaidInAll(ctx context.Context, account missions.AccountID) (uint64, error)
}

type Accounts interface {
	Linked(ctx context.Context, account missions.AccountID) (bool, error)
}

func New(store Store, accounts Accounts, outbox cpatomic.Outbox) Payroll {
	return Payroll{store: store, accounts: accounts, outbox: outbox}
}

type Payroll struct {
	store    Store
	accounts Accounts
	outbox   cpatomic.Outbox
}

// Pay runs in a transaction: MissionsPaid is recorded with the payments, or neither is. It pays each mission done
// drawn since missions.Since(at), so a guest's is paid at a sign-in within two days. A mission pays XP, which
// progression counts from MissionsDone: nothing is granted here.
func (p Payroll) Pay(ctx context.Context, account missions.AccountID, at time.Time) error {
	slate, err := p.store.Slate(ctx, account, missions.Since(at))
	if err != nil {
		return fmt.Errorf("failed to read the account's missions: %w", err)
	}
	if _, due := slate.WithPayments(); len(due) == 0 {
		return nil
	}

	linked, err := p.accounts.Linked(ctx, account)
	if err != nil {
		return err //nolint:wrapcheck // the reader named it.
	}
	if !linked {
		return nil
	}

	var paid []missions.MissionID
	if err := p.store.ChangeSlate(ctx, account, missions.Since(at), func(slate missions.Slate) missions.Slate {
		next, payments := slate.WithPayments()
		paid = payments
		return next
	}); err != nil {
		return fmt.Errorf("failed to keep the payments: %w", err)
	}

	if len(paid) == 0 {
		return nil
	}
	inAll, err := p.store.PaidInAll(ctx, account)
	if err != nil {
		return fmt.Errorf("failed to count the account's missions paid: %w", err)
	}

	if err := p.outbox.Record(ctx, &missionsv1.MissionsPaid{AccountId: account.String(), PaidInAll: inAll}); err != nil {
		return fmt.Errorf("failed to tell the payments: %w", err)
	}
	return nil
}
