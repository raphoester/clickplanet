// Package bounces is every address Cloudflare answered as a permanent bounce: promo sends it no marketing mail again.
// The sign-in code and support's mail still go to it.
package bounces

import (
	"context"
	"strings"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
)

type AccountID = accounts.AccountID

// Of is an address as the store keeps it: a mailbox's domain and, at every provider the game meets, its local part,
// in any case, are one address.
func Of(address cpmail.Address) cpmail.Address {
	return cpmail.Address(strings.ToLower(string(address)))
}

type Store interface {
	Bounced(ctx context.Context, address cpmail.Address) (bool, error)
	// The account whose mail bounced, so its forget takes the address too. Kept again, the first stays.
	Keep(ctx context.Context, address cpmail.Address, account AccountID, at time.Time) error
	Forget(ctx context.Context, account AccountID) error
}
