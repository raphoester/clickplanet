package commerce

import (
	"errors"
	"time"
)

var ErrMonth = errors.New("choose a complete UTC month in YYYY-MM format")

func MonthStart(month string, now time.Time) (time.Time, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Year() == 0 || start.AddDate(0, 1, 0).After(now) {
		return time.Time{}, ErrMonth
	}
	return start, nil
}
