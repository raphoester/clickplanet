package decisions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrCapped = errors.New("the task's decisions of the last hour are spent")

type Limiter interface {
	Reserve(ctx context.Context, task Task, limit int, at time.Time) error
}

type Desk struct {
	settings map[Task]Settings
	limiter  Limiter
}

func NewDesk(settings map[Task]Settings, limiter Limiter) Desk {
	return Desk{settings: settings, limiter: limiter}
}

func (d Desk) Settings(task Task) (Settings, error) {
	if !task.Valid() {
		return Settings{}, fmt.Errorf("%w: %q", ErrUnknownTask, task)
	}
	settings, known := d.settings[task]
	if !known {
		return d.settings[""], nil
	}
	return settings, nil
}

func (d Desk) Take(ctx context.Context, task Task, at time.Time) (Settings, error) {
	settings, err := d.Settings(task)
	if err != nil {
		return Settings{}, err
	}
	if settings.CallsPerHour > 0 {
		if err := d.limiter.Reserve(ctx, task, settings.CallsPerHour, at); err != nil {
			return Settings{}, fmt.Errorf("reserve request: %w", err)
		}
	}
	return settings, nil
}

func NewDecisionID() (DecisionID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DecisionID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return DecisionID(id), nil
}
