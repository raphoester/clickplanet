//go:build testing

package wallets

import "github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"

func New(account AccountID) Wallet {
	return Wallet{account: account, paid: map[rates.Kind]uint64{}}
}
