package decisions

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
)

type Task string

var shape = regexp.MustCompile("^[a-z][a-z0-9_]*[.][a-z][a-z0-9_]*$")
var (
	ErrUnknownTask = errors.New("invalid task name")
	ErrNoModel     = errors.New("no model")
	ErrBadEffort   = errors.New("an effort the API does not take")
	ErrNoMaxTokens = errors.New("no max tokens")
	ErrBadLimits   = errors.New("negative retries or hourly cap")
	ErrNoTimeout   = errors.New("no timeout")
)

func (t Task) Valid() bool {
	return shape.MatchString(string(t))
}

type Settings struct {
	Model        string
	Effort       string
	MaxTokens    int64
	Timeout      time.Duration
	Retries      int
	CallsPerHour int
}

func (s Settings) Validate() error {
	if s.Model == "" {
		return ErrNoModel
	}
	if _, err := PriceOf(s.Model); err != nil {
		return err
	}
	switch s.Effort {
	case "none":
		if s.Model != cpopenai.DefaultModel {
			return fmt.Errorf("%w: %q", ErrBadEffort, s.Effort)
		}
	case "low", "medium", "high", "xhigh", "max":
	default:
		return fmt.Errorf("%w: %q", ErrBadEffort, s.Effort)
	}
	if s.MaxTokens <= 0 {
		return ErrNoMaxTokens
	}
	if s.Retries < 0 || s.CallsPerHour < 0 {
		return ErrBadLimits
	}
	if s.Timeout <= 0 {
		return ErrNoTimeout
	}
	return nil
}
