//go:build testing

package messages

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
)

// The flag each account plays for; an account it does not name plays for none.
type FakeFlags map[AccountID]string

func (f FakeFlags) Flag(_ context.Context, account AccountID) (Pledge, error) {
	return Pledge{Flag: f[account]}, nil
}

// FakeClosedFlags is the flag each account plays for, every one of them closed.
type FakeClosedFlags map[AccountID]string

func (f FakeClosedFlags) Flag(_ context.Context, account AccountID) (Pledge, error) {
	return Pledge{Flag: f[account], Closed: true}, nil
}

var ErrFlagsDown = errors.New("planet does not answer")

type FailingFlags struct{}

func (FailingFlags) Flag(context.Context, AccountID) (Pledge, error) {
	return Pledge{}, ErrFlagsDown
}

// The clashes each account sits in; every clash it names is open, and one it does not name seats nobody.
type FakeSeats map[AccountID][]uuid.UUID

func (f FakeSeats) Seat(_ context.Context, clash uuid.UUID, account AccountID) (Seat, error) {
	return Seat{Seated: slices.Contains(f[account], clash)}, nil
}

// FakeEndedSeats seats as FakeSeats does, every clash over.
type FakeEndedSeats map[AccountID][]uuid.UUID

func (f FakeEndedSeats) Seat(_ context.Context, clash uuid.UUID, account AccountID) (Seat, error) {
	return Seat{Seated: slices.Contains(f[account], clash), Over: true}, nil
}
