package journeys

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

const RetentionDays = 14

var ErrFull = errors.New("daily shop report limit reached")

type Dimensions interface {
	GetProduct() string
	GetEntry() string
	GetDevice() string
	GetSource() string
	GetExperiment() string
}

func Valid(d Dimensions) bool {
	return product(d.GetProduct()) &&
		slices.Contains([]string{"", "menu", "profile", "tag", "chat", "flag", "mail", "season", "collection", "country"}, d.GetEntry()) &&
		slices.Contains([]string{"", "android", "iphone", "desktop", "other"}, d.GetDevice()) &&
		slices.Contains([]string{"", "mail", "unknown"}, d.GetSource()) &&
		slices.Contains([]string{"", "control", "variant", "a", "b"}, d.GetExperiment())
}

func product(id string) bool {
	switch id {
	case "", "shekels", "freeze", "flag", "flag.week", "flag.month", "flag.year",
		"nameplate.aurora", "nameplate.solar", "nameplate.tidal", "pack.pl", "pack.pw", "pack.void", "emotes.rivals", "frame.orbit":
		return true
	}
	season, ok := strings.CutPrefix(id, "supporter.")
	n, err := strconv.ParseUint(season, 10, 32)
	return ok && err == nil && strconv.FormatUint(n, 10) == season
}

func Tenure(created, now time.Time) string {
	switch {
	case created.IsZero(), created.After(now):
		return "unknown"
	case now.Sub(created) < 24*time.Hour:
		return "day_one"
	case now.Sub(created) < 7*24*time.Hour:
		return "week_one"
	default:
		return "returning"
	}
}

func Start(now time.Time, days uint32) time.Time {
	return now.UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-int(days))
}
