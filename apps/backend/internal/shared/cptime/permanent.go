package cptime

import (
	"math"
	"time"
)

// Permanent is the reserved whole-second value that fits chat's int32 moderation history.
// Store the last whole protobuf timestamp so normal expiry comparisons and lifts still work.
const Permanent = math.MaxInt32 * time.Second

func Expiry(at time.Time, duration time.Duration) time.Time {
	if duration == Permanent {
		return Never()
	}
	return at.Add(duration)
}

func Never() time.Time {
	return time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC)
}
