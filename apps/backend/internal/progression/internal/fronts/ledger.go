package fronts

import (
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

// Ledger is what planet's ledger holds of a page of accounts, each read before its bound, and where it ended.
type Ledger struct {
	End      Position
	Accounts map[accounts.AccountID]LedgerTakes
}

type LedgerTakes struct {
	Takes     []Takes
	Forgotten []Forgotten
}

func (l Ledger) Filling(account accounts.AccountID, bound Bound) Change {
	below := bound.Before
	if bound.End {
		below = l.End
	}
	read, ok := l.Accounts[account]
	if !ok {
		return Filling(below, []Takes{}, []Forgotten{})
	}
	return Filling(below, read.Takes, read.Forgotten)
}
