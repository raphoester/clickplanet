package schedule

import (
	"context"
	"errors"
	"time"
)

// Store keeps the entries.
type Store interface {
	// Entry is ErrUnknownEntry when none has this id.
	Entry(ctx context.Context, id EntryID) (Entry, error)
	// Unended is every entry that ends after a time.
	Unended(ctx context.Context, at time.Time) ([]Entry, error)
	Save(ctx context.Context, entry Entry) error
	Delete(ctx context.Context, id EntryID) error
}

// Keeper is a module that plays the schedule's sets: planet, the antibot, the boxes, the bonuses, the quizzes and the
// missions modules.
type Keeper interface {
	// Keeps is nil when the module keeps a set of this name, an ErrUnknownSet that names the module when not, and
	// ErrNoSets when the module keeps none at all (an antibot that is off).
	Keeps(ctx context.Context, set SetName) error
}

type IDProvider interface {
	NewID() (EntryID, error)
}

// Playable is nil when at least one module keeps the set: each module that keeps none of it plays its own default
// (cprules), so a set may be one module's alone. A name no module keeps is a typo, refused with each module named.
func Playable(ctx context.Context, set SetName, keepers ...Keeper) error {
	var errs []error
	for _, keeper := range keepers {
		err := keeper.Keeps(ctx, set)
		switch {
		case err == nil:
			return nil
		case errors.Is(err, ErrNoSets):
		default:
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Defaults are the modules that keep no set of the name the schedule played, and play their own default for it.
type Defaults []string

// With adds the module when it played default for another set.
func (d Defaults) With(module, asked, played string) Defaults {
	if played == "" || played == asked {
		return d
	}
	return append(d, module)
}
