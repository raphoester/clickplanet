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
		r                          rules.Rules
		length, countdown, rematch float64
		bots, knockOut             string
	)
	loot := LootColumns()
	err := s.db.On(ctx).QueryRowContext(ctx, `
		SELECT seats, seats_per_nation, extract(epoch FROM match_length), extract(epoch FROM countdown),
		       extract(epoch FROM rematch_countdown), clicks_per_second, click_burst, enemy_click_cost,
		       bot_difficulty, near_km, capitals_apart, knock_out, `+loot.Select+`
		FROM rules WHERE name = 'default'`,
	).Scan(append([]any{
		&r.Seats, &r.SeatsPerNation, &length, &countdown, &rematch, &r.ClicksPerSec, &r.ClickBurst,
		&r.EnemyClickCost, &bots, &r.NearKm, &r.CapitalsApart, &knockOut,
	}, loot.Into(&r.Loot)...)...)
	if err != nil {
		return rules.Rules{}, fmt.Errorf("failed to read the rules in force: %w", err)
	}
	loot.Done(&r.Loot)
	r.Length = time.Duration(length * float64(time.Second))
	r.Countdown = time.Duration(countdown * float64(time.Second))
	r.RematchCountdown = time.Duration(rematch * float64(time.Second))
	r.Bots = rules.Difficulty(bots)
	r.KnockOut = rules.KnockOut(knockOut)
	r.Size = rules.DefaultSize
	if err := r.Validate(); err != nil {
		return rules.Rules{}, fmt.Errorf("the rules in force are not playable: %w", err)
	}
	return r, nil
}
