package get_budget_usecase

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

type ClickBudgetReader interface {
	Peek(key cpratelimit.Key) cpratelimit.State
}

type Pricer interface {
	Price(country string) clicks.Price
}

func New(budgets ClickBudgetReader, pricer Pricer, buckets clicks.Buckets, freeze func() clicks.Freeze) *UseCase {
	return &UseCase{budgets: budgets, pricer: pricer, buckets: buckets, freeze: freeze}
}

type UseCase struct {
	Support clicks.SupportReader
	budgets ClickBudgetReader
	pricer  Pricer
	buckets clicks.Buckets
	freeze  func() clicks.Freeze
}

func (u *UseCase) Execute(ctx context.Context, country string) (clicks.Budget, bool) {
	if u.budgets == nil {
		return clicks.Budget{}, false
	}

	payer := clicks.PayerOf(ctx)
	var cost int
	if u.Support != nil {
		if side := u.Support.SupportOf(payer.Account); side.Supporting {
			cost, country = side.Cost, side.Flag
		}
	}
	var price clicks.Price
	if cost == 0 {
		price = u.pricer.Price(country)
	} else {
		price = clicks.PriceWithoutToll(country)
	}
	keys := u.buckets.Keys(payer, price)
	states := make([]cpratelimit.State, len(keys))
	for i, key := range keys {
		states[i] = u.budgets.Peek(key)
	}

	budget := u.buckets.BudgetOf(payer, states, price)
	budget.Frozen = u.freeze()
	return budget.InActions(cost), true
}
