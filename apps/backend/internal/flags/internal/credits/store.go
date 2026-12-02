package credits

import "context"

type Store interface {
	// The credit, ErrUnknownCredit when none is kept, locked to the end of the transaction a change reads it in.
	Credit(ctx context.Context, id CreditID) (Credit, error)
	Save(ctx context.Context, credit Credit) error
}

// IDProvider draws the id of a credit the operator gives.
type IDProvider interface {
	NewID() (CreditID, error)
}
