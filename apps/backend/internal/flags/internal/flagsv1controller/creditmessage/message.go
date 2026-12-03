package creditmessage

import (
	"fmt"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
)

func PeriodOf(period flagsv1.TimePeriod) (grants.Period, error) {
	switch period {
	case flagsv1.TimePeriod_TIME_PERIOD_WEEK:
		return grants.Week, nil
	case flagsv1.TimePeriod_TIME_PERIOD_MONTH:
		return grants.Month, nil
	case flagsv1.TimePeriod_TIME_PERIOD_YEAR:
		return grants.Year, nil
	case flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %v", grants.ErrInvalidPeriod, period)
}

func SourceOf(source flagsv1.CreditSource) (credits.Source, error) {
	switch source {
	case flagsv1.CreditSource_CREDIT_SOURCE_COINS:
		return credits.Coins, nil
	case flagsv1.CreditSource_CREDIT_SOURCE_OPERATOR:
		return credits.Operator, nil
	case flagsv1.CreditSource_CREDIT_SOURCE_UNSPECIFIED:
	}
	return "", fmt.Errorf("%w: %v", credits.ErrInvalidSource, source)
}

// Period is the wire's period of one kept; a period no credit holds is unspecified.
func Period(period grants.Period) flagsv1.TimePeriod {
	switch period {
	case grants.Week:
		return flagsv1.TimePeriod_TIME_PERIOD_WEEK
	case grants.Month:
		return flagsv1.TimePeriod_TIME_PERIOD_MONTH
	case grants.Year:
		return flagsv1.TimePeriod_TIME_PERIOD_YEAR
	}
	return flagsv1.TimePeriod_TIME_PERIOD_UNSPECIFIED
}

// Source is the wire's source of one kept; a source no credit holds is unspecified.
func Source(source credits.Source) flagsv1.CreditSource {
	switch source {
	case credits.Coins:
		return flagsv1.CreditSource_CREDIT_SOURCE_COINS
	case credits.Operator:
		return flagsv1.CreditSource_CREDIT_SOURCE_OPERATOR
	}
	return flagsv1.CreditSource_CREDIT_SOURCE_UNSPECIFIED
}
