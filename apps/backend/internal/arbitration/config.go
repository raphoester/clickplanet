package arbitration

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpredis"
)

const (
	openAI    = "openai"
	anthropic = "anthropic"
)

type Config struct {
	Database  cppg.Config
	Redis     cpredis.Config
	Defaults  TaskConfig
	Provider  string
	OpenAI    cpopenai.Config
	Anthropic cpanthropic.Config
	Tasks     TasksConfig
}

type TasksConfig map[string]TaskConfig

type TaskConfig struct {
	Model string
	// low, medium, high, xhigh or max. OpenAI also accepts none.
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
	if err := c.validateTask(c.Defaults.settings()); err != nil {
		return fmt.Errorf("arbitration.defaults: %w", err)
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("arbitration.database: %w", err)
	}
	for task, settings := range c.Tasks.settings() {
		if !task.Valid() {
			return fmt.Errorf("arbitration.tasks: %w: %q", decisions.ErrUnknownTask, task)
		}
		if err := c.validateTask(settings); err != nil {
			return fmt.Errorf("arbitration.tasks.%s: %w", task, err)
		}
	}
	return nil
}

func (c Config) provider() string {
	return cmp.Or(c.Provider, openAI)
}

func (c Config) validateTask(settings decisions.Settings) error {
	if err := settings.Validate(); err != nil {
		return err
	}
	switch c.provider() {
	case openAI:
		if settings.Model == cpopenai.DefaultModel {
			return nil
		}
	case anthropic:
		if strings.HasPrefix(settings.Model, "claude-") {
			return nil
		}
	default:
		return fmt.Errorf("unknown arbitration provider %q", c.Provider)
	}
	return fmt.Errorf("model %q does not match provider %q", settings.Model, c.provider())
}
