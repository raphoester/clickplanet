package sales_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpletterhead"
)

var ends = time.Date(2026, 11, 30, 22, 59, 0, 0, time.UTC)

func TestTheTimeLeftIsItsLargestWholeUnitRoundedDown(t *testing.T) {
	sale := sales.New(50, ends)
	for left, words := range map[time.Duration]string{
		72*time.Hour + 5*time.Hour: "3 days",
		48 * time.Hour:             "2 days",
		47 * time.Hour:             "47 hours",
		2 * time.Hour:              "2 hours",
		90 * time.Minute:           "1 hour",
		59 * time.Minute:           "59 minutes",
		30 * time.Second:           "1 minute",
	} {
		assert.Equal(t, words, sale.EndsIn(ends.Add(-left)), left.String())
	}
}

func TestTheLookCrossesEachFullPriceOutBesideTheSales(t *testing.T) {
	sale := sales.New(50, ends,
		sales.Plan{Period: "week", Amount: 400, Currency: "eur"},
		sales.Plan{Period: "month", Amount: 999, Currency: "usd"},
		sales.Plan{Period: "year", Amount: 6000, Currency: "chf"},
	)

	assert.Equal(t, &cpletterhead.Sale{
		Cut: "−50%",
		Plans: []cpletterhead.Plan{
			{Name: "1 week", Was: "€4.00", Now: "€2.00"},
			{Name: "1 month", Was: "$9.99", Now: "$5.00"},
			{Name: "1 year", Was: "60.00 CHF", Now: "30.00 CHF"},
		},
		EndsIn: "Ends in 2 days",
	}, sale.Look(ends.Add(-50*time.Hour)), "a cent rounded as Stripe rounds a percent off")
}
