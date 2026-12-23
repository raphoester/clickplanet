package throttle_click

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks/usecases/click_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

type Limiter interface {
	TakeAll(n float64, keys ...cpratelimit.Key) (bool, []cpratelimit.State)
	Peek(key cpratelimit.Key) cpratelimit.State
}

type Pricer interface {
	Price(country string) clicks.Price
}

// Discount is what a click on the tile takes from the bank: a whole one, or less inside a rally's ring of its flag. A
// failed read answers a whole one with its error.
type Discount interface {
	Cost(ctx context.Context, flag string, tile uint32) (float64, error)
}

func New(
	implementation click_usecase.IUseCase, limiter Limiter, pricer Pricer, discount Discount, buckets clicks.Buckets,
) *UseCase {
	return &UseCase{implementation: implementation, limiter: limiter, pricer: pricer, discount: discount, buckets: buckets}
}

type UseCase struct {
	implementation click_usecase.IUseCase
	limiter        Limiter
	pricer         Pricer
	discount       Discount
	buckets        clicks.Buckets
}

func (u *UseCase) Execute(ctx context.Context, in click_usecase.In) (click_usecase.Out, error) {
	var price clicks.Price
	cost := float64(in.AdvanceCost)
	switch {
	case in.Advance == nil:
		price = u.pricer.Price(in.CountryID)
		cost = 1
		if !price.Rules.NoBonuses {
			// A failed read was told by the discount's log, and prices the click whole.
			cost, _ = u.discount.Cost(ctx, in.CountryID, in.TileID)
		}
	case in.AdvanceCost < 1:
		return click_usecase.Out{}, clicks.ErrOccupationTarget
	default:
		price = clicks.PriceWithoutToll(in.CountryID)
	}
	if price.Rules.NoBonuses && (in.Spread || in.Enclose) {
		return click_usecase.Out{}, clicks.ErrBonusesDisabled
	}

	payer := clicks.PayerOf(ctx)
	keys := u.buckets.Keys(payer, price)
	var states []cpratelimit.State
	var allowed, checked bool
	debit := func() bool {
		if !checked {
			checked = true
			allowed, states = u.limiter.TakeAll(cost, keys...)
		}
		return allowed
	}
	if in.Occupation != nil || in.Advance != nil {
		in.Debit = debit
	} else if !debit() {
		return click_usecase.Out{Budget: u.buckets.BudgetOf(payer, states, price), Limited: true}, clicks.ErrThrottled
	}

	out, err := u.implementation.Execute(ctx, in)
	if !checked {
		return out, err
	}
	if len(out.Sprung) > 0 {
		// The traps the click sprang drained the bank: the answer says what it holds now.
		for i, key := range keys {
			states[i] = u.limiter.Peek(key)
		}
	}
	out.Budget, out.Limited = u.buckets.BudgetOf(payer, states, price), true
	if allowed {
		out.Budget.Spent = cost
	}
	out.Budget = out.Budget.InActions(in.AdvanceCost)

	return out, err
}
