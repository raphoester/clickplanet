package arbitration

import (
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

type Config struct {
	Database  cppg.Config
	Redis     cpredis.Config
	Defaults  TaskConfig
	Anthropic cpanthropic.Config
	Tasks     TasksConfig
}

type TasksConfig map[string]TaskConfig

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

func (c TaskConfig) settings() decisions.Settings {
	return decisions.Settings{
		Model: c.Model, Effort: c.Effort, MaxTokens: c.MaxTokens, Timeout: c.Timeout, Retries: c.Retries,
		CallsPerHour: c.CallsPerHour,
	}
}

func (c TasksConfig) settings() map[decisions.Task]decisions.Settings {
	settings := make(map[decisions.Task]decisions.Settings, len(c))
	for name, task := range c {
		settings[decisions.Task(name)] = task.settings()
	}
	return settings
}

func (c Config) Validate() error {
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("arbitration.redis: %w", err)
	}
	if err := c.Defaults.settings().Validate(); err != nil {
		return fmt.Errorf("arbitration.defaults: %w", err)
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("arbitration.database: %w", err)
	}
	for task, settings := range c.Tasks.settings() {
		if !task.Valid() {
			return fmt.Errorf("arbitration.tasks: %w: %q", decisions.ErrUnknownTask, task)
		}
		if err := settings.Validate(); err != nil {
			return fmt.Errorf("arbitration.tasks.%s: %w", task, err)
		}
	}
	return nil
}
