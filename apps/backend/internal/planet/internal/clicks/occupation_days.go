package clicks

import (
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type DayPlayed struct {
	Account cpsession.AccountID
	At      time.Time
}

// OccupationDays keeps each account's first paid action of a UTC day on the occupation, for it or against it, until a
// flush tells it. It remembers the last day in memory only: a restart tells the day again.
type OccupationDays struct {
	last   map[cpsession.AccountID]time.Time
	untold []DayPlayed
}

func (d *OccupationDays) Add(account cpsession.AccountID, at time.Time) {
	if account == cpsession.NoAccount {
		return
	}
	day := at.UTC().Truncate(24 * time.Hour)
	if last, ok := d.last[account]; ok && !last.Before(day) {
		return
	}
	if d.last == nil {
		d.last = make(map[cpsession.AccountID]time.Time)
	}
	d.last[account] = day
	d.untold = append(d.untold, DayPlayed{Account: account, At: at})
}

func (d *OccupationDays) Drain() []DayPlayed {
	untold := d.untold
	d.untold = nil
	return untold
}

func (d *OccupationDays) Retry(failed []DayPlayed) {
	d.untold = slices.Concat(failed, d.untold)
}

func (d *OccupationDays) Forget(account cpsession.AccountID) {
	delete(d.last, account)
	d.untold = slices.DeleteFunc(d.untold, func(played DayPlayed) bool { return played.Account == account })
}
