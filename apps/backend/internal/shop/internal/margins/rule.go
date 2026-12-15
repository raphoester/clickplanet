// Package margins says whether a euro charge still leaves money once VAT and Stripe's fee are taken from it.
package margins

import (
	"errors"
	"fmt"
)

var ErrInvalid = errors.New("not a charge rule")

// Rule is a worst case: the highest VAT a buyer can owe and the dearest way a card can be paid.
type Rule struct {
	fixedCents         uint32
	percentBasisPoints uint32
	vatPercent         uint32
	minimumCents       uint32
}

type Snapshot struct {
	// Stripe's fixed fee per charge.
	FixedCents uint32
	// Stripe's percent fee, in hundredths of a percent: 565 is 5.65%.
	PercentBasisPoints uint32
	// The VAT inside a tax-inclusive price: 27 is 27%.
	VATPercent uint32
	// The smallest amount Stripe charges.
	MinimumCents uint32
}

func (s Snapshot) Restore() (Rule, error) {
	if s.VATPercent >= 100 || s.MinimumCents == 0 || uint64(s.PercentBasisPoints)*uint64(100+s.VATPercent) >= 1_000_000 {
		return Rule{}, fmt.Errorf("%w: %+v", ErrInvalid, s)
	}
	return Rule{
		fixedCents: s.FixedCents, percentBasisPoints: s.PercentBasisPoints, vatPercent: s.VATPercent,
		minimumCents: s.MinimumCents,
	}, nil
}

// Leaves is true when a tax-inclusive charge keeps more than zero once its VAT and the fee are paid.
// cents/(1+VAT) − fixed − cents×percent > 0, scaled by 10,000×(100+VAT) to stay in integers.
func (r Rule) Leaves(cents uint32) bool {
	c, vat := uint64(cents), uint64(100+r.vatPercent)
	return c*1_000_000 > uint64(r.fixedCents)*10_000*vat+c*uint64(r.percentBasisPoints)*vat
}

// Allows is true for a charge Stripe takes and that leaves money.
func (r Rule) Allows(cents uint32) bool {
	return cents >= r.minimumCents && r.Leaves(cents)
}

// Floor is the smallest charge the rule allows.
func (r Rule) Floor() uint32 {
	floor := r.minimumCents
	for !r.Leaves(floor) {
		floor++
	}
	return floor
}
