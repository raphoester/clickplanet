// Package sales is the shop's sale as a mail tells it: what it takes off, when it ends, and each plan's price crossed
// out beside the sale's, written at the send, since a mail shows no live clock.
package sales

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

// Plan is one the shop sells, at its full price.
type Plan struct {
	// "week", "month", "year".
	Period string
	// In the currency's smallest unit, taxes included.
	Amount uint32
	// ISO 4217, lower case.
	Currency string
}

type Sale struct {
	percent uint32
	endsAt  time.Time
	plans   []Plan
}

func New(percent uint32, endsAt time.Time, plans ...Plan) Sale {
	return Sale{percent: percent, endsAt: endsAt, plans: append([]Plan(nil), plans...)}
}

func (s Sale) Percent() uint32   { return s.percent }
func (s Sale) EndsAt() time.Time { return s.endsAt }

// Reader is the shop's sale now: nil while none runs.
type Reader interface {
	Sale(ctx context.Context) (*Sale, error)
}

// EndsIn is the time left in its largest whole unit, rounded down: "2 days" from 48 hours, "5 hours" from 2, "1 hour",
// then minutes.
func (s Sale) EndsIn(now time.Time) string {
	left := s.endsAt.Sub(now)
	switch {
	case left >= 48*time.Hour:
		return strconv.Itoa(int(left/(24*time.Hour))) + " days"
	case left >= 2*time.Hour:
		return strconv.Itoa(int(left/time.Hour)) + " hours"
	case left >= time.Hour:
		return "1 hour"
	case left >= 2*time.Minute:
		return strconv.Itoa(int(left/time.Minute)) + " minutes"
	default:
		return "1 minute"
	}
}

// Look is the sale nudge's box in the mail: the cut on a gold tag, each plan's price crossed out beside the sale's,
// and the time left. Its few words are the game's, in English, as the Unsubscribe line is: no scenario edits them.
func (s Sale) Look(now time.Time) *cpletterhead.Sale {
	plans := make([]cpletterhead.Plan, 0, len(s.plans))
	for _, plan := range s.plans {
		cut := (uint64(plan.Amount)*uint64(100-s.percent) + 50) / 100
		plans = append(plans, cpletterhead.Plan{
			Name: "1 " + plan.Period, Was: price(uint64(plan.Amount), plan.Currency), Now: price(cut, plan.Currency),
		})
	}
	return &cpletterhead.Sale{
		Cut: "−" + strconv.FormatUint(uint64(s.percent), 10) + "%", Plans: plans, EndsIn: "Ends in " + s.EndsIn(now),
	}
}

var symbols = map[string]string{"eur": "€", "usd": "$", "gbp": "£"}

func price(amount uint64, currency string) string {
	written := fmt.Sprintf("%d.%02d", amount/100, amount%100)
	if symbol, ok := symbols[currency]; ok {
		return symbol + written
	}
	return written + " " + strings.ToUpper(currency)
}
