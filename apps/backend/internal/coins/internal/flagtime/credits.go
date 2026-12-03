package flagtime

import (
	"context"
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

var ErrRefused = errors.New("the flags module refused the credit for good")

// Credit is what a purchase asks the flags module to hold for its buyer, under the purchase's id.
type Credit struct {
	Purchase ID
	Account  wallets.AccountID
	Period   Period
}

// Credits holds the flag time once per purchase, the same when asked again.
type Credits interface {
	Hold(ctx context.Context, credit Credit) error
}
