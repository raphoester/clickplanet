package wallets

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
)

var (
	ErrUnknownKind = errors.New("a kind of mission the coins pay no rate for")
	ErrNoCoins     = errors.New("give or take at least one coin")
	ErrNoReason    = errors.New("an operator's entry says why")
	ErrTooFew      = errors.New("the account holds fewer coins")
	ErrTooMany     = errors.New("too many coins at once")
)

type Wallet struct {
	account AccountID
	balance uint64
	paid    map[rates.Kind]uint64
}

type Snapshot struct {
	Account AccountID
	Balance uint64
	Paid    map[rates.Kind]uint64
}

func (s Snapshot) Restore() Wallet {
	return Wallet{account: s.Account, balance: s.Balance, paid: maps.Clone(s.Paid)}
}

func (w Wallet) TakeSnapshot() Snapshot {
	return Snapshot{Account: w.account, Balance: w.balance, Paid: maps.Clone(w.paid)}
}

type MissionsDone struct {
	DoneInAll uint64
	Goals     map[rates.Kind]uint64
}

func (w Wallet) Paid(done MissionsDone, rated rates.Rates, at time.Time) (paid Wallet, entries []Entry, changed bool, err error) {
	paid = w.TakeSnapshot().Restore()
	if paid.paid == nil {
		paid.paid = map[rates.Kind]uint64{}
	}
	var coins uint64
	for kind, goals := range done.Goals {
		rate, known := rated[kind]
		if !known {
			return Wallet{}, nil, false, fmt.Errorf("%w: %q", ErrUnknownKind, kind)
		}
		if goals <= paid.paid[kind] {
			continue
		}
		coins += rate.Of(goals - paid.paid[kind])
		paid.paid[kind] = goals
		changed = true
	}
	if coins == 0 {
		return paid, nil, changed, nil
	}
	if coins > math.MaxInt64 {
		return Wallet{}, nil, false, fmt.Errorf("%w: %d", ErrTooMany, coins)
	}
	paid.balance += coins
	return paid, []Entry{{
		ID: MissionsEntryOf(w.account, done.DoneInAll), Account: w.account, Coins: int64(coins), Source: FromMissions, At: at,
	}}, true, nil
}

func (w Wallet) Granted(id EntryID, coins uint64, by Operator, reason string, at time.Time) (Wallet, Entry, error) {
	if err := checked(coins, reason); err != nil {
		return Wallet{}, Entry{}, err
	}
	granted := w.TakeSnapshot().Restore()
	granted.balance += coins
	return granted, Entry{
		ID: id, Account: w.account, Coins: int64(coins), Source: FromOperator, At: at, Operator: by, Reason: reason,
	}, nil
}

func (w Wallet) Taken(id EntryID, coins uint64, by Operator, reason string, at time.Time) (Wallet, Entry, error) {
	if err := checked(coins, reason); err != nil {
		return Wallet{}, Entry{}, err
	}
	if coins > w.balance {
		return Wallet{}, Entry{}, fmt.Errorf("%w: %d asked, %d held", ErrTooFew, coins, w.balance)
	}
	taken := w.TakeSnapshot().Restore()
	taken.balance -= coins
	return taken, Entry{
		ID: id, Account: w.account, Coins: -int64(coins), Source: FromOperator, At: at, Operator: by, Reason: reason,
	}, nil
}

func checked(coins uint64, reason string) error {
	if coins == 0 {
		return ErrNoCoins
	}
	if coins > math.MaxInt64 {
		return fmt.Errorf("%w: %d", ErrTooMany, coins)
	}
	if reason == "" {
		return ErrNoReason
	}
	return nil
}

func (w Wallet) Spent(id EntryID, coins uint64, at time.Time) (Wallet, Entry, error) {
	if coins == 0 {
		return Wallet{}, Entry{}, ErrNoCoins
	}
	if coins > w.balance {
		return Wallet{}, Entry{}, fmt.Errorf("%w: %d asked, %d held", ErrTooFew, coins, w.balance)
	}
	spent := w.TakeSnapshot().Restore()
	spent.balance -= coins
	return spent, Entry{ID: id, Account: w.account, Coins: -int64(coins), Source: ForPurchase, At: at}, nil //nolint:gosec // under the balance, a bigint.
}

func (w Wallet) Refunded(id EntryID, coins uint64, at time.Time) (Wallet, Entry, error) {
	if coins == 0 {
		return Wallet{}, Entry{}, ErrNoCoins
	}
	if coins > math.MaxInt64 {
		return Wallet{}, Entry{}, fmt.Errorf("%w: %d", ErrTooMany, coins)
	}
	refunded := w.TakeSnapshot().Restore()
	refunded.balance += coins
	return refunded, Entry{ID: id, Account: w.account, Coins: int64(coins), Source: FromRefund, At: at}, nil
}
