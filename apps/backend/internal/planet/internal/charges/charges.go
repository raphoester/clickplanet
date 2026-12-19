package charges

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

var (
	ErrNotHeld = errors.New("no such charge held")
	ErrOff     = errors.New("this charge is disabled by the current rules")
)

type Store interface {
	// Change runs under a lock on the holder, and keeps what it answers when that differs: an empty hand as no row.
	Change(ctx context.Context, holder Holder, change func(Held) (Held, error)) error
	Held(ctx context.Context, holder Holder) (Held, error)
}

func NewCharges(store Store, rules func() Rules) Charges {
	return Charges{store: store, rules: rules}
}

type Charges struct {
	store Store
	rules func() Rules
}

func (c Charges) Held(ctx context.Context, holder Holder) (Held, error) {
	if holder == NoHolder {
		return Held{}, nil
	}

	held, err := c.store.Held(ctx, holder)
	if err != nil {
		return Held{}, fmt.Errorf("failed to read what %s holds: %w", holder, err)
	}
	return held, nil
}

type Gain struct {
	Paid   []Kind
	Before Held
	After  Held
}

func (g Gain) Count(kind Kind) int {
	return g.After.Count(kind) - g.Before.Count(kind)
}

func (g Gain) Kept() int {
	kept := 0
	for _, kind := range slices.Compact(slices.Sorted(slices.Values(g.Paid))) {
		kept += g.Count(kind)
	}
	return kept
}

func (c Charges) Grant(ctx context.Context, holder Holder, kind Kind, amount int) (Gain, error) {
	if holder == NoHolder {
		return Gain{}, nil
	}

	rules := c.rules()
	var gain Gain
	if err := c.store.Change(ctx, holder, func(held Held) (Held, error) {
		gain = held.Gain(kind, amount, rules)
		return gain.After, nil
	}); err != nil {
		return Gain{}, fmt.Errorf("failed to grant %s %d %s: %w", holder, amount, kind, err)
	}
	return gain, nil
}

func (c Charges) Fill(ctx context.Context, holder Holder, kinds []Kind) (Gain, error) {
	if holder == NoHolder {
		return Gain{}, nil
	}

	rules := c.rules()
	var gain Gain
	if err := c.store.Change(ctx, holder, func(held Held) (Held, error) {
		gain = held.Filling(kinds, rules)
		return gain.After, nil
	}); err != nil {
		return Gain{}, fmt.Errorf("failed to fill %s's %v: %w", holder, kinds, err)
	}
	return gain, nil
}

// Spend checks the current switch under the holder lock, including for charges kept from another rule set.
func (c Charges) Spend(ctx context.Context, holder Holder, kind Kind) error {
	if holder == NoHolder {
		return ErrNotHeld
	}

	if err := c.store.Change(ctx, holder, func(held Held) (Held, error) {
		if c.rules().Off(kind) {
			return held, ErrOff
		}
		spent, ok := held.spent(kind)
		if !ok {
			return held, ErrNotHeld
		}
		return spent, nil
	}); err != nil {
		return fmt.Errorf("failed to spend a charge of %s: %w", holder, err)
	}
	return nil
}

func (c Charges) Return(ctx context.Context, holder Holder, back func(Held) Held) error {
	if err := c.store.Change(ctx, holder, func(held Held) (Held, error) {
		return back(held), nil
	}); err != nil {
		return fmt.Errorf("failed to give %s back a charge: %w", holder, err)
	}
	return nil
}
