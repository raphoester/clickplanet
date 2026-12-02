package played

import (
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

// Days is how many days an account played, as progression decided it last: a day with a take.
type Days struct {
	account   wallets.AccountID
	days      uint64
	decidedAt time.Time
}

// None is an account progression told nothing of yet: no day played.
func None(account wallets.AccountID) Days {
	return Days{account: account}
}

// Decided is the count progression told, when it was decided after the one kept: told late or twice, it changes
// nothing.
func (d Days) Decided(days uint64, at time.Time) (Days, bool) {
	if !at.After(d.decidedAt) {
		return d, false
	}
	d.days, d.decidedAt = days, at
	return d, true
}

type Snapshot struct {
	Account   wallets.AccountID
	Days      uint64
	DecidedAt time.Time
}

func (s Snapshot) Restore() Days {
	return Days{account: s.Account, days: s.Days, decidedAt: s.DecidedAt}
}

func (d Days) TakeSnapshot() Snapshot {
	return Snapshot{Account: d.account, Days: d.days, DecidedAt: d.decidedAt}
}
