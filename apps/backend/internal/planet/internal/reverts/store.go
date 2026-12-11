package reverts

import (
	"context"
	"time"
)

type Store interface {
	Add(ctx context.Context, revert Revert) error
	// Change runs under a lock on the revert, and keeps the state and the counts it answers: never its caller nor who
	// asked it, which only Forget and Blank take off. ErrNoRevert for none.
	Change(ctx context.Context, id ID, change func(Revert) (Revert, error)) error
	// Next is the oldest revert that has not ended, by the time it was asked: false for none.
	Next(ctx context.Context) (ID, bool, error)
	// Forget takes the account off every revert: as the player reverted, and as the operator who asked it.
	Forget(ctx context.Context, account AccountID) error
	// Blank takes the address off every revert of a scope asked before the time, once it ended.
	Blank(ctx context.Context, before time.Time) error
}
