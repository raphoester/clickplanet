package decisions

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpratelimit"
)

var ErrCapped = errors.New("the task's decisions of the last hour are spent")

type Limiter interface {
	Take(key string) (bool, cpratelimit.State)
}

type Desk struct {
	settings map[Task]Settings
	caps     map[Task]Limiter
}

func NewDesk(settings map[Task]Settings, caps map[Task]Limiter) Desk {
	return Desk{settings: settings, caps: caps}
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

func (d Desk) Take(task Task) error {
	limiter, capped := d.caps[task]
	if _, overridden := d.settings[task]; !overridden {
		limiter, capped = d.caps[""]
	}
	if !capped {
		return nil
	}
	if taken, _ := limiter.Take(string(task)); !taken {
		return ErrCapped
	}
	return nil
}

func NewDecisionID() (DecisionID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return DecisionID{}, fmt.Errorf("failed to generate a uuidv7: %w", err)
	}
	return DecisionID(id), nil
}
