package calls

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var ErrCapped = errors.New("the task's calls of the last hour are spent")

type Limiter interface {
	Take(key string) (bool, cpratelimit.State)
}

// The settings of each task, and the cap of its calls: a task with no limiter has none.
type Desk struct {
	settings map[Task]Settings
	caps     map[Task]Limiter
}

func NewDesk(settings map[Task]Settings, caps map[Task]Limiter) Desk {
	return Desk{settings: settings, caps: caps}
}

func (d Desk) Settings(task Task) (Settings, error) {
	settings, known := d.settings[task]
	if !known {
		return Settings{}, fmt.Errorf("%w: %q", ErrUnknownTask, string(task))
	}
	return settings, nil
}

// Takes one call off the task's cap: ErrCapped when none is left.
func (d Desk) Take(task Task) error {
	limiter, capped := d.caps[task]
	if !capped {
		return nil
	}
	if taken, _ := limiter.Take(string(task)); !taken {
		return ErrCapped
	}
	return nil
}

func NewCallID() (CallID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return CallID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return CallID(id), nil
}
