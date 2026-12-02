package played

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type Store interface {
	// Days is None for an account progression told nothing of, locked to the end of the transaction it is read in.
	Days(ctx context.Context, account wallets.AccountID) (Days, error)
	// DaysPlayed is the count kept, 0 for none.
	DaysPlayed(ctx context.Context, account wallets.AccountID) (uint64, error)
	Save(ctx context.Context, days Days) error
	Forget(ctx context.Context, account wallets.AccountID) error
}
