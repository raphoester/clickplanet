package stats

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

// Coins hears the days each account played: they sell flag time from a number of days.
type Coins interface {
	KeepDaysPlayed(ctx context.Context, account accounts.AccountID, days uint64) error
}
