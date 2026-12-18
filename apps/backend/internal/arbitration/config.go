package arbitration

import (
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/evals"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type Config struct {
	Evaluations evals.Config
	Database    cppg.Config
	// No key: nothing is sent, and each game module does what it did with no judge.
	Anthropic cpanthropic.Config
	Tasks     TasksConfig
}

type TasksConfig struct {
	FlagSubmission TaskConfig
	ChatReport     TaskConfig
}

type TaskConfig struct {
	Model string
	// low, medium, high, xhigh or max.
	Effort    string
	MaxTokens int64
	Timeout   time.Duration
	Retries   int
	// 0 is no cap.
	CallsPerHour int
}

func (c TaskConfig) settings() calls.Settings {
	return calls.Settings{
		Model: c.Model, Effort: c.Effort, MaxTokens: c.MaxTokens, Timeout: c.Timeout, Retries: c.Retries,
		CallsPerHour: c.CallsPerHour,
	}
}

func (c TasksConfig) settings() map[calls.Task]calls.Settings {
	return map[calls.Task]calls.Settings{
		calls.FlagSubmission: c.FlagSubmission.settings(),
		calls.ChatReport:     c.ChatReport.settings(),
	}
}

func (c Config) Validate() error {
	if err := c.Evaluations.Validate(); err != nil {
		return fmt.Errorf("arbitration.evaluations: %w", err)
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("arbitration.database: %w", err)
	}
	for task, settings := range c.Tasks.settings() {
		if err := settings.Validate(); err != nil {
			return fmt.Errorf("arbitration.tasks.%s: %w", task, err)
		}
	}
	return nil
}
