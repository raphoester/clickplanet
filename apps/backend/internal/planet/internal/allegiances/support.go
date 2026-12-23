package allegiances

import (
	"context"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

type Occupation interface {
	clicks.SupportReader
	SetSupport(account, country string, opening clicks.MapVersion, join bool, until time.Time) error
}

// Keep the country in its own book. The occupation and the temporary
// pledge go away together, even across a saved world or an arena.
func (b Book) WithOccupation(world Occupation, streams Teller) Book {
	b.world, b.streams = world, streams
	return b
}

func (b Book) PledgeSupport(ctx context.Context, payer clicks.Payer, opening clicks.MapVersion, join bool) error {
	account := AccountOf(payer)
	if account == NoAccount {
		return ErrNoAccount
	}
	if b.world == nil || opening.Epoch == 0 {
		return clicks.ErrOccupationTarget
	}
	var flag string
	changed := false
	err := b.store.Change(ctx, account, func(a Allegiance) (Allegiance, error) {
		flag = a.flag
		if flag == "" {
			return a, Refusal{Reason: ErrNoFlag}
		}
		now := b.clock.Now()
		side := b.world.SupportOf(payer.Account)
		changed = side.Supporting != join
		if b.lock() {
			return a, Refusal{Flag: flag, Reason: ErrLocked, Locked: true}
		}
		if join && changed {
			if now.Before(a.ChangeableAt()) {
				return a, Refusal{Flag: flag, Reason: ErrChangedTooSoon, Until: a.ChangeableAt()}
			}
			if err := clicks.CheckFlag(ctx, b.countries, flag); err != nil {
				return a, fmt.Errorf("check flag before joining: %w", err)
			}
		}
		return a, b.world.SetSupport(payer.Account, flag, opening, join, ChangedAt(now).ChangeableAt())
	})
	if err != nil {
		return fmt.Errorf("change occupation pledge: %w", err)
	}
	if changed && b.streams != nil {
		// Refresh private streams. Their mine subscription stays on the
		// returning country and remains muted while the player is away.
		b.streams.Pledged(account, flag, flag)
	}
	return nil
}
