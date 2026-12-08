package scenarios

import (
	"context"
	"time"
)

type Store interface {
	// Every scenario, by name.
	All(ctx context.Context) ([]Scenario, error)
	// ErrUnknownScenario for none of that name.
	Scenario(ctx context.Context, name Name) (Scenario, error)
	// A new one, or the one of its name replaced whole.
	Save(ctx context.Context, scenario Scenario, at time.Time) error
}
