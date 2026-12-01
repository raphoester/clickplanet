package moves

import "context"

type Store interface {
	// Change runs under a lock on the account and the flag, and keeps what it answers: the zero Offer for none yet.
	Change(ctx context.Context, account AccountID, flag string, change func(Offer) (Offer, error)) error
	// Waiting is the account's first offer that waits, the oldest first: ErrNoOffer for none.
	Waiting(ctx context.Context, account AccountID) (Offer, error)
}
