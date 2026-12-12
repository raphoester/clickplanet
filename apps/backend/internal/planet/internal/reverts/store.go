package reverts

import (
	"context"
	"time"
)

type Store interface {
	Add(ctx context.Context, revert Revert) error
	// StopRunning retires one job left by a dead process. Only the runner's startup calls this.
	StopRunning(ctx context.Context, at time.Time) (Revert, bool, error)
	// ReleaseClaim returns an unacknowledged claim to the queue. The sole worker has not started it.
	ReleaseClaim(ctx context.Context, at time.Time) (Revert, bool, error)
	// Claim atomically takes the oldest waiting revert, breaking ties by ID.
	Claim(ctx context.Context, at time.Time) (Revert, bool, error)
	// Finish stores the result of a running job. Retrying the same result is safe. The returned
	// record reflects any deletion since the claim, even when the worker still has the old identity.
	Finish(ctx context.Context, result Revert) (Revert, error)
	// Forget takes the account off every revert: as the player reverted, and as the operator who asked it.
	Forget(ctx context.Context, account AccountID) error
	// Blank takes the address off every revert of a scope asked before the time, once it ended.
	Blank(ctx context.Context, before time.Time) error
}
