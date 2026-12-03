package flagtime

import (
	"errors"
	"fmt"
	"strings"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var (
	ErrInvalidSale = errors.New("not a flag time sale")
	ErrNotOnSale   = errors.New("this flag time is not on sale at this price")
	ErrTooNew      = errors.New("the account has not played enough days to buy flag time")
)

// Period is how much flag time an offer holds, in the flags module's words.
type Period string

const (
	Week  Period = "week"
	Month Period = "month"
	Year  Period = "year"
)

func PeriodOf(period flagsv1.TimePeriod) (Period, bool) {
	switch period {
	case flagsv1.TimePeriod_TIME_PERIOD_WEEK:
		return Week, true
	case flagsv1.TimePeriod_TIME_PERIOD_MONTH:
		return Month, true
	case flagsv1.TimePeriod_TIME_PERIOD_YEAR:
		return Year, true
	case flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED:
	}
	return "", false
}

// Theirs is the period in the flags module's words; one no offer holds is unspecified.
func (p Period) Theirs() flagsv1.TimePeriod {
	switch p {
	case Week:
		return flagsv1.TimePeriod_TIME_PERIOD_WEEK
	case Month:
		return flagsv1.TimePeriod_TIME_PERIOD_MONTH
	case Year:
		return flagsv1.TimePeriod_TIME_PERIOD_YEAR
	}
	return flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED
}

type Offer struct {
	Period Period
	Price  uint64
}

// Sale is the flag time on sale, in the page's order, and the days an account must have played to buy it.
type Sale struct {
	DaysPlayed uint32
	Offers     []Offer
}

// SaleOf refuses a period that does not read, a price of 0 and a period sold twice, each named.
func SaleOf(sale *coinsv1.FlagTimeSale) (Sale, error) {
	var problems []string
	read := Sale{DaysPlayed: sale.GetDaysPlayed()}
	seen := cpcolls.NewSet[Period]()
	for i, offer := range sale.GetOffers() {
		period, ok := PeriodOf(offer.GetPeriod())
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("flag_time.offers[%d] has no period", i))
		case offer.GetPrice() == 0:
			problems = append(problems, fmt.Sprintf("flag_time.offers[%d] costs 0", i))
		case seen.Contains(period):
			problems = append(problems, fmt.Sprintf("flag_time.offers[%d] sells a %s again", i, period))
		default:
			seen.Add(period)
			read.Offers = append(read.Offers, Offer{Period: period, Price: offer.GetPrice()})
		}
	}
	if len(problems) > 0 {
		return Sale{}, fmt.Errorf("%w: %s", ErrInvalidSale, strings.Join(problems, "; "))
	}
	return read, nil
}

func (s Sale) Snapshot() *coinsv1.FlagTimeSale {
	offers := make([]*coinsv1.FlagTimeOffer, 0, len(s.Offers))
	for _, offer := range s.Offers {
		offers = append(offers, &coinsv1.FlagTimeOffer{Period: offer.Period.Theirs(), Price: offer.Price})
	}
	return &coinsv1.FlagTimeSale{DaysPlayed: s.DaysPlayed, Offers: offers}
}

// Sold is the offer wanted, when it is on sale at that price to an account that played that many days.
func (s Sale) Sold(wanted Offer, played uint64) (Offer, error) {
	found := false
	for _, offer := range s.Offers {
		found = found || offer == wanted
	}
	if !found {
		return Offer{}, fmt.Errorf("%w: a %s for %d", ErrNotOnSale, wanted.Period, wanted.Price)
	}
	if played < uint64(s.DaysPlayed) {
		return Offer{}, fmt.Errorf("%w: %d of %d", ErrTooNew, played, s.DaysPlayed)
	}
	return wanted, nil
}
