//go:build testing

package moves

import (
	"context"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// TestWorld is the world's map with no lock, where every flag plays and each account holds the tiles Held says.
type TestWorld struct {
	Held map[AccountID]int
}

func (w TestWorld) Playable(context.Context, string) (bool, error) { return true, nil }

func (w TestWorld) Stage() clicks.Stage { return clicks.WorldStage }

func (w TestWorld) HeldBy(account AccountID) int { return w.Held[account] }

func (w TestWorld) Offers(store Store, clock cptime.Clock) Offers {
	return NewOffers(store, w, func() bool { return false }, w, w, clock)
}
