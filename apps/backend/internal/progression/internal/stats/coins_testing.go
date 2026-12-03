//go:build testing

package stats

import (
	"context"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

var _ Coins = (*ToldCoins)(nil)

// ToldCoins keeps each count told.
type ToldCoins struct {
	mu   sync.Mutex
	told []uint64
}

func (c *ToldCoins) KeepDaysPlayed(_ context.Context, _ accounts.AccountID, days uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.told = append(c.told, days)
	return nil
}

func (c *ToldCoins) Told() []uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]uint64(nil), c.told...)
}
