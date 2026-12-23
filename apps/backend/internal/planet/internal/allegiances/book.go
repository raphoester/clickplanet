package allegiances

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const readTimeout = time.Second

var ErrUnread = errors.New("the flag an account plays for could not be read")

type Store interface {
	Allegiance(ctx context.Context, account Account) (Allegiance, error)
	// Change runs under a lock on the account, and keeps what it answers when that differs from what it was handed.
	Change(ctx context.Context, account Account, change func(Allegiance) (Allegiance, error)) error
}

// Tells the other modules a flag an account set or changed, once it is written: no previous for a first flag.
type Teller interface {
	Pledged(account Account, flag string, previous string)
}

// Tellers tells every pledge to each of them.
type Tellers []Teller

func (t Tellers) Pledged(account Account, flag string, previous string) {
	for _, each := range t {
		each.Pledged(account, flag, previous)
	}
}

func NewBook(
	store Store, countries clicks.Flags, lock func() Lock, standing Standing, clock cptime.Clock, teller Teller,
) Book {
	return Book{store: store, countries: countries, lock: lock, standing: standing, clock: clock, teller: teller}
}

type Book struct {
	world     Occupation
	streams   Teller
	store     Store
	countries clicks.Flags
	lock      func() Lock
	standing  Standing
	clock     cptime.Clock
	teller    Teller
}

func (b Book) Pledge(ctx context.Context, payer clicks.Payer, flag string) error {
	account := AccountOf(payer)
	if account == NoAccount {
		return ErrNoAccount
	}
	if err := clicks.CheckFlag(ctx, b.countries, flag); err != nil {
		return err //nolint:wrapcheck // the check names it.
	}

	at, lock := b.clock.Now(), b.lock()
	standing := standingFunc(func(flag string) bool { return b.standing.Stands(flag) && b.playable(ctx, flag) })
	var previous string
	changed := false
	if err := b.store.Change(ctx, account, func(allegiance Allegiance) (Allegiance, error) {
		if allegiance.flag != flag && b.world != nil && b.world.SupportOf(payer.Account).Supporting {
			return allegiance, clicks.ErrOccupationTarget
		}
		pledged, err := allegiance.Pledged(flag, at, lock, standing)
		previous, changed = allegiance.flag, err == nil && pledged.flag != allegiance.flag
		return pledged, err
	}); err != nil {
		return fmt.Errorf("account %s may not play for %q: %w", account, flag, err)
	}

	if changed {
		b.teller.Pledged(account, flag, previous)
	}
	return nil
}

func (b Book) Release(ctx context.Context, account Account) error {
	if err := b.store.Change(ctx, account, func(allegiance Allegiance) (Allegiance, error) {
		return allegiance.Released(), nil
	}); err != nil {
		return fmt.Errorf("could not release account %s from its wait: %w", account, err)
	}

	return nil
}

// FlagOf is the flag the caller's account plays for: none for a caller with no account, or one that pledged none.
func (b Book) FlagOf(ctx context.Context, payer clicks.Payer) (string, error) {
	account := AccountOf(payer)
	if account == NoAccount {
		return "", nil
	}

	read, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	allegiance, err := b.store.Allegiance(read, account)
	if err != nil {
		return "", fmt.Errorf("%w: account %s: %w", ErrUnread, account, err)
	}

	return allegiance.TakeSnapshot().Flag, nil
}

// BonusesAllowed resolves the account's own flag even for powers like a
// refill, whose request carries no flag. Never trust a code sent by a tab.
func (b Book) BonusesAllowed(ctx context.Context, payer clicks.Payer) (bool, error) {
	if b.world != nil {
		if side := b.world.SupportOf(payer.Account); side.Supporting {
			return !cpflags.RulesFor(side.Flag).NoBonuses, nil
		}
	}
	if !cpflags.CountryBonusRestrictions() {
		return true, nil
	}
	flag, err := b.FlagOf(ctx, payer)
	if err != nil {
		return false, fmt.Errorf("check bonus rights: %w", err)
	}
	return !cpflags.RulesFor(flag).NoBonuses, nil
}

// Played is the flag a play of the caller is for: its allegiance's, so a page that holds a stale flag still plays for
// the one its account pledged. A caller with no account plays for the flag asked, and so does an account whose flag
// cannot be read (ErrUnread, which refuses nobody) or that asked for no flag the game plays (the play refuses it).
func (b Book) Played(ctx context.Context, payer clicks.Payer, asked string) (string, error) {
	account := AccountOf(payer)
	if account == NoAccount {
		return asked, nil
	}
	if b.world != nil {
		if side := b.world.SupportOf(payer.Account); side.Supporting {
			return side.Flag, nil
		}
	}

	read, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	allegiance, err := b.store.Allegiance(read, account)
	if err != nil {
		return asked, fmt.Errorf("%w: account %s: %w", ErrUnread, account, err)
	}
	flag, err := allegiance.Played()
	if err == nil {
		return flag, nil
	}
	if !b.playable(ctx, asked) {
		return asked, nil
	}
	return asked, fmt.Errorf("account %s may not play for %q: %w", account, asked, err)
}

func (b Book) playable(ctx context.Context, flag string) bool {
	playable, err := b.countries.Playable(ctx, flag)
	return err != nil || playable
}

// standingFunc stands a flag the arena keeps in and the catalog lets play: a closed flag's players change at once.
type standingFunc func(flag string) bool

func (f standingFunc) Stands(flag string) bool { return f(flag) }
