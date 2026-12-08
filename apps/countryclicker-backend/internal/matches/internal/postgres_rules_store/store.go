package postgres_rules_store

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
)

type Store struct {
	db cppg.Conn
}

var _ rules.Store = Store{}

func New(db cppg.Conn) Store {
	return Store{db: db}
}

func (s Store) InForce(ctx context.Context) (rules.Rules, error) {
	var (
		r                                 rules.Rules
		length, countdown, rematch, bombs float64
		bots                              string
	)
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT seats, seats_per_nation, extract(epoch FROM match_length), extract(epoch FROM countdown),
		       extract(epoch FROM rematch_countdown), clicks_per_second, click_burst, bot_difficulty, near_km,
		       capital_shields, extract(epoch FROM bomb_every), bomb_rings, bombs_held
		FROM rules WHERE name = 'default'`,
	).Scan(&r.Seats, &r.SeatsPerNation, &length, &countdown, &rematch, &r.ClicksPerSec, &r.ClickBurst, &bots,
		&r.NearKm, &r.CapitalShields, &bombs, &r.BombRings, &r.BombsHeld)
	if err != nil {
		return rules.Rules{}, fmt.Errorf("failed to read the rules in force: %w", err)
	}
	r.Length = time.Duration(length * float64(time.Second))
	r.Countdown = time.Duration(countdown * float64(time.Second))
	r.RematchCountdown = time.Duration(rematch * float64(time.Second))
	r.Bots = rules.Difficulty(bots)
	r.BombEvery = time.Duration(bombs * float64(time.Second))
	if err := r.Validate(); err != nil {
		return rules.Rules{}, fmt.Errorf("the rules in force are not playable: %w", err)
	}
	return r, nil
}
