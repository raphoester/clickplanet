package flagmissions

import (
	"errors"
	"time"
)

var ErrRefused = errors.New("scoring refused the points for good")

type Grant struct {
	Mission MissionID
	Flag    string
	Points  uint32
	At      time.Time
}
