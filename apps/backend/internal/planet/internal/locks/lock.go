package locks

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type ID = clicks.LockID

type TransferID = clicks.TransferID

type AccountID = cpsession.AccountID

var (
	ErrInvalid     = errors.New("not a lock planet can keep")
	ErrFreed       = errors.New("the lock is freed")
	ErrOtherHolder = errors.New("the lock belongs to another holder")
	ErrUnknown     = errors.New("no such lock")
)

const MostTiles = 1000

type Lock struct {
	id       ID
	holder   AccountID
	lockedAt time.Time
	freed    bool
	freedAt  time.Time
}

type Snapshot struct {
	ID       ID
	Holder   AccountID
	LockedAt time.Time
	Freed    bool
	FreedAt  time.Time
}

func Taken(id ID, holder AccountID, at time.Time) Lock {
	return Lock{id: id, holder: holder, lockedAt: at.UTC()}
}

func FreedUnseen(id ID, at time.Time) Lock {
	return Lock{id: id, lockedAt: at.UTC(), freed: true, freedAt: at.UTC()}
}

func (s Snapshot) Restore() (Lock, error) {
	if s.ID == clicks.NoLock {
		return Lock{}, fmt.Errorf("%w: no id", ErrInvalid)
	}
	if s.Holder == cpsession.NoAccount && !s.Freed {
		return Lock{}, fmt.Errorf("%w: lock %s has no holder", ErrInvalid, s.ID)
	}
	if s.Freed == s.FreedAt.IsZero() {
		return Lock{}, fmt.Errorf("%w: lock %s freed %t at %s", ErrInvalid, s.ID, s.Freed, s.FreedAt)
	}
	return Lock{id: s.ID, holder: s.Holder, lockedAt: s.LockedAt.UTC(), freed: s.Freed, freedAt: s.FreedAt.UTC()}, nil
}

func (l Lock) TakeSnapshot() Snapshot {
	return Snapshot{ID: l.id, Holder: l.holder, LockedAt: l.lockedAt, Freed: l.freed, FreedAt: l.freedAt}
}

func CheckTiles(tiles []uint32) error {
	if len(tiles) == 0 || len(tiles) > MostTiles {
		return fmt.Errorf("%w: %d tiles, from 1 to %d", ErrInvalid, len(tiles), MostTiles)
	}
	return nil
}

func (l Lock) CheckTake(holder AccountID) error {
	if l.freed {
		return fmt.Errorf("%w: lock %s", ErrFreed, l.id)
	}
	if l.holder != holder {
		return fmt.Errorf("%w: lock %s", ErrOtherHolder, l.id)
	}
	return nil
}

func (l Lock) CheckOpen() error {
	if l.freed {
		return fmt.Errorf("%w: lock %s", ErrFreed, l.id)
	}
	return nil
}

func (l Lock) Freed(at time.Time) Lock {
	if !l.freed {
		l.freed, l.freedAt = true, at.UTC()
	}
	return l
}

func IDOf(value string) (ID, error) {
	id, err := uuidOf("lock", value)
	return ID(id), err
}

func TransferIDOf(value string) (TransferID, error) {
	id, err := uuidOf("transfer", value)
	return TransferID(id), err
}

func AccountIDOf(value string) (AccountID, error) {
	id, err := uuidOf("account", value)
	return AccountID(id), err
}

func uuidOf(what, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%w: %s id %q", ErrInvalid, what, value)
	}
	return id, nil
}
