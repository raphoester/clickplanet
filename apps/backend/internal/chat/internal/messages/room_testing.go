//go:build testing

package messages

import (
	"context"
	"errors"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpflags"
)

// The flag each account plays for; an account it does not name plays for none.
type FakeFlags map[AccountID]string

func (f FakeFlags) TemporaryFlag(_ context.Context, account AccountID) (string, error) {
	if cpflags.RulesFor(f[account]).Temporary {
		return f[account], nil
	}
	return "", nil
}

func (f FakeFlags) Flag(_ context.Context, account AccountID) (Pledge, error) {
	return Pledge{Flag: f[account]}, nil
}

// FakeClosedFlags is the flag each account plays for, every one of them closed.
type FakeClosedFlags map[AccountID]string

func (FakeClosedFlags) TemporaryFlag(context.Context, AccountID) (string, error) {
	return "", nil
}

func (f FakeClosedFlags) Flag(_ context.Context, account AccountID) (Pledge, error) {
	return Pledge{Flag: f[account], Closed: true}, nil
}

var ErrFlagsDown = errors.New("planet does not answer")

type FailingFlags struct{}

func (FailingFlags) TemporaryFlag(context.Context, AccountID) (string, error) {
	return "", ErrFlagsDown
}

func (FailingFlags) Flag(context.Context, AccountID) (Pledge, error) {
	return Pledge{}, ErrFlagsDown
}

// The rooms each account writes in; every room it names is open, and one it does not name has no writer.
type FakeWriters map[AccountID][]Room

func (f FakeWriters) Writer(_ context.Context, room Room, account AccountID) (Writer, error) {
	return Writer{Writes: slices.Contains(f[account], room)}, nil
}

// FakeClosedRooms has writers as FakeWriters does, every room closed.
type FakeClosedRooms map[AccountID][]Room

func (f FakeClosedRooms) Writer(_ context.Context, room Room, account AccountID) (Writer, error) {
	return Writer{Writes: slices.Contains(f[account], room), Closed: true}, nil
}
