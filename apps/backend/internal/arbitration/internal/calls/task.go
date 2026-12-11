package calls

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

type Task string

const (
	FlagSubmission Task = "flag_submission"
	ChatReport     Task = "chat_report"
)

var Tasks = []Task{FlagSubmission, ChatReport}

var (
	ErrUnknownTask = errors.New("no such task")
	ErrNoModel     = errors.New("no model")
	ErrBadEffort   = errors.New("an effort the API does not take")
	ErrNoMaxTokens = errors.New("no max tokens")
	ErrNoTimeout   = errors.New("no timeout")
)

func (t Task) known() bool {
	return slices.Contains(Tasks, t)
}

// What a task's calls are sent with.
type Settings struct {
	Model     string
	Effort    string
	MaxTokens int64
	Timeout   time.Duration
	Retries   int
	// 0 is no cap.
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
	case "low", "medium", "high", "xhigh", "max":
	default:
		return fmt.Errorf("%w: %q", ErrBadEffort, s.Effort)
	}
	if s.MaxTokens <= 0 {
		return ErrNoMaxTokens
	}
	if s.Timeout <= 0 {
		return ErrNoTimeout
	}
	return nil
}
