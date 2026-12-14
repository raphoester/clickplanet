package clash

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidID = errors.New("an id is a uuid")

type ID uuid.UUID

func NewID() ID { return ID(uuid.Must(uuid.NewV7())) }

func IDOf(value string) (ID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil {
		return ID{}, fmt.Errorf("%w: clash %q", ErrInvalidID, value)
	}
	return ID(parsed), nil
}

func (i ID) String() string { return uuid.UUID(i).String() }

type AccountID uuid.UUID

func AccountIDOf(value string) (AccountID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil {
		return AccountID{}, fmt.Errorf("%w: account %q", ErrInvalidID, value)
	}
	return AccountID(parsed), nil
}

func (a AccountID) String() string { return uuid.UUID(a).String() }

// A lock planet holds a bet's tiles under: one per bet and lock round, so a round given back never blocks the next.
type LockID uuid.UUID

func NewLockID() LockID { return LockID(uuid.Must(uuid.NewV7())) }

func (l LockID) String() string { return uuid.UUID(l).String() }

type Country string

type TileID uint32
