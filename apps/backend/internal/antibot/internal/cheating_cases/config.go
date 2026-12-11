package cheating_cases

import (
	"errors"
	"fmt"
	"time"
)

var ErrNegativeCap = errors.New("a negative number of captures an hour")

// Config bounds the reads of planet's memory the reports cause: a flood of reports must not load the box.
type Config struct {
	CapturesPerHour int
}

const defaultCapturesPerHour = 6

// A report told later than this, as at a first deploy that reads the stream from its start, is the backfill's: the
// ledger has moved on, and the cap is for reports as they come.
const lateAfter = time.Hour

func Late(report Report, now time.Time) bool {
	return now.Sub(report.At) > lateAfter
}

func (c Config) Validate() error {
	if c.CapturesPerHour < 0 {
		return fmt.Errorf("cheatingCases.capturesPerHour: %w: %d", ErrNegativeCap, c.CapturesPerHour)
	}
	return nil
}

func (c Config) WithDefaults() Config {
	if c.CapturesPerHour == 0 {
		c.CapturesPerHour = defaultCapturesPerHour
	}
	return c
}

// Full: the captures at report time in the last hour leave room for none more.
func (c Config) Full(capturedInTheLastHour int) bool {
	return capturedInTheLastHour >= c.WithDefaults().CapturesPerHour
}
