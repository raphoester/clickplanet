package fronts

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Store interface {
	// Fronts is each account's front, a new one for an account it keeps nothing of, with none of what it counted.
	Fronts(ctx context.Context, accounts []accounts.AccountID) ([]Front, error)
	// Record makes the change under the account's lock, on the front with what it counted of the change's parts and
	// events, and keeps no part counted before the settled time.
	Record(ctx context.Context, account accounts.AccountID, change Change) error
	Forget(ctx context.Context, account accounts.AccountID) error
}
