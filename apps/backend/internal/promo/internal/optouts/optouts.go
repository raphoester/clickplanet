// The accounts that said no to the marketing emails. Every other signed-in account gets them: no row means in.
package optouts

import (
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
)

type AccountID = accounts.AccountID

// A guest has no address: nothing is written to it away from the page, so it has no emails to turn on or off.
var ErrGuest = errors.New("only a signed-in account gets marketing emails; sign in first")
