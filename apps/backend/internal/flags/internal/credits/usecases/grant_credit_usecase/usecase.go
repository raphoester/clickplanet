package grant_credit_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type In struct {
	Credit  credits.CreditID
	Account catalog.AccountID
	Period  grants.Period
	Source  credits.Source
}

const timeout = 5 * time.Second

func New(clock cptime.Clock, db cpatomic.Transactioner, store credits.Store) *UseCase {
	return &UseCase{clock: clock, db: db, store: store}
}

type UseCase struct {
	clock cptime.Clock
	db    cpatomic.Transactioner
	store credits.Store
}

// Execute keeps the credit for its account, once: given again under its id, it keeps nothing more.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	credit, err := credits.Granted(in.Credit, in.Account, in.Period, in.Source, u.clock.Now())
	if err != nil {
		return err //nolint:wrapcheck // the credit names it.
	}
	if err := u.db.InTx(ctx, func(ctx context.Context) error {
		kept, err := u.store.Credit(ctx, in.Credit)
		if errors.Is(err, credits.ErrUnknownCredit) {
			return u.store.Save(ctx, credit) //nolint:wrapcheck // the store names it.
		}
		if err != nil {
			return fmt.Errorf("failed to read the credit: %w", err)
		}
		return kept.GivenAgain(credit) //nolint:wrapcheck // the credit names it.
	}); err != nil {
		return fmt.Errorf("failed to grant the credit %s: %w", in.Credit, err)
	}
	return nil
}

func (u *UseCase) Replace(ctx context.Context, id credits.CreditID) error {
	original, err := u.store.Credit(ctx, id)
	if err != nil {
		return fmt.Errorf("read spent credit: %w", err)
	}
	kept := original.TakeSnapshot()
	if !kept.Used {
		return nil
	}
	return u.Execute(ctx, In{Credit: id.Replacement(), Account: kept.Account, Period: kept.Period, Source: kept.Source})
}
