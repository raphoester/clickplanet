package announce_usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/players"
	"github.com/raphoester/clickplanet.lol-backend/internal/player/internal/presence"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Introducer interface {
	Execute(ctx context.Context, account players.AccountID) (players.Player, error)
}

type Visits interface {
	Record(visit presence.Visit)
}

type LastSeen interface {
	Seen(ctx context.Context, account players.AccountID, at time.Time) error
}

type CountryChecker interface {
	CheckCountry(country string) bool
}

type In struct {
	Account players.AccountID
	Country string
	IP      string
}

type UseCase struct {
	introducer Introducer
	visits     Visits
	lastSeen   LastSeen
	countries  CountryChecker
	clock      cptime.Clock
	tagSalt    string
}

func New(
	introducer Introducer, visits Visits, lastSeen LastSeen, countries CountryChecker, clock cptime.Clock, tagSalt string,
) *UseCase {
	return &UseCase{introducer: introducer, visits: visits, lastSeen: lastSeen, countries: countries, clock: clock, tagSalt: tagSalt}
}

func (u *UseCase) Execute(ctx context.Context, in In) error {
	if !u.countries.CheckCountry(in.Country) {
		return fmt.Errorf("%w: %q", presence.ErrUnknownCountry, in.Country)
	}

	player, err := u.introducer.Execute(ctx, in.Account)
	if err != nil {
		return fmt.Errorf("failed to name the player: %w", err)
	}

	now := u.clock.Now()
	u.visits.Record(presence.NewVisit(in.Account, player, players.TagOf(u.tagSalt, in.IP), in.Country, now))

	if player.Guest() {
		return nil
	}
	if err := u.lastSeen.Seen(ctx, in.Account, now); err != nil {
		return fmt.Errorf("failed to keep when the player was seen: %w", err)
	}
	return nil
}
