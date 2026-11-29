package grant_season_top_usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/titles"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ErrNotAPlayer = errors.New("not a signed-in player: a guest earns no title")

type Accounts interface {
	Account(ctx context.Context, account accounts.AccountID) (accounts.Account, error)
}

type Titles interface {
	Held(ctx context.Context, account accounts.AccountID) (titles.IDs, error)
	Grant(ctx context.Context, grants titles.Holdings, at time.Time) error
}

// Feed is the account's open streams, which announce a title earned.
type Feed interface {
	Publish(account accounts.AccountID, earned titles.IDs)
}

type Executor interface {
	Execute(ctx context.Context, in In) (Granted, error)
}

type In struct {
	Season  finales.Season
	Place   uint32
	Account accounts.AccountID
	DryRun  bool
}

type Granted struct {
	Title titles.Standing
	// False when the account held the title already: nothing changed.
	Granted bool
}

type UseCase struct {
	accounts Accounts
	titles   Titles
	feed     Feed
	clock    cptime.Clock
}

var _ Executor = (*UseCase)(nil)

func New(accounts Accounts, titles Titles, feed Feed, clock cptime.Clock) *UseCase {
	return &UseCase{accounts: accounts, titles: titles, feed: feed, clock: clock}
}

// Execute gives the season's top title to a signed-in player that does not hold it, and tells its open streams. A
// second call changes nothing.
func (u *UseCase) Execute(ctx context.Context, in In) (Granted, error) {
	top, err := titles.SeasonTopOf(in.Season, in.Place)
	if err != nil {
		return Granted{}, err //nolint:wrapcheck // SeasonTopOf named it.
	}
	standing := titles.StandingAlone(top)

	account, err := u.accounts.Account(ctx, in.Account)
	if err != nil {
		return Granted{}, fmt.Errorf("failed to ask player about the account: %w", err)
	}
	if !account.Linked() {
		return Granted{Title: standing}, ErrNotAPlayer
	}

	held, err := u.titles.Held(ctx, in.Account)
	if err != nil {
		return Granted{}, fmt.Errorf("failed to read the titles: %w", err)
	}
	if slices.Contains(held, top.ID()) {
		return Granted{Title: standing, Granted: false}, nil
	}
	if in.DryRun {
		return Granted{Title: standing, Granted: true}, nil
	}

	if err := u.titles.Grant(ctx, titles.Holdings{in.Account: {top.ID()}}, u.clock.Now()); err != nil {
		return Granted{}, fmt.Errorf("failed to grant the title: %w", err)
	}
	u.feed.Publish(in.Account, titles.IDs{top.ID()})
	return Granted{Title: standing, Granted: true}, nil
}
