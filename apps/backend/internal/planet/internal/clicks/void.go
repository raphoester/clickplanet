package clicks

import (
	"github.com/google/uuid"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// VoidStrikes groups the direct hits saved with one world checkpoint.
type VoidStrikes struct {
	Batch uuid.UUID
	Hits  map[cpsession.AccountID]int64
}

func (s *VoidStrikes) Add(account cpsession.AccountID) {
	if account == cpsession.NoAccount {
		return
	}
	if s.Hits == nil {
		s.Batch = uuid.New()
		s.Hits = make(map[cpsession.AccountID]int64)
	}
	s.Hits[account]++
}

// Flushes are serialized. Keep the failed batch's identity even when new
// hits came in while waiting for an uncertain commit.
func (s *VoidStrikes) Retry(failed VoidStrikes) {
	if len(failed.Hits) == 0 {
		return
	}
	for account, hits := range s.Hits {
		failed.Hits[account] += hits
	}
	*s = failed
}

// VoidTarget identifies the tissue seen by a player, including the
// growth beat so a later strand on the same tile is a different target.
type VoidTarget struct {
	Opening MapVersion
	Tile    uint32
	Born    int
}

// SpreadAim records the covered part of a disc. A zero target means
// protected tissue: neither a strike nor a land claim is permitted.
type SpreadAim map[uint32]VoidTarget

// VoidChange is either the complete overlay of a dense map or one ordered
// patch. Neither path overwrites the claim underneath the tissue.
type VoidChange struct {
	Opening                 MapVersion
	Origin, Spore           uint32
	ExtraSpores             []uint32
	SporeIn, Counter        int
	Area, Hearts, Remaining int
	Paused                  bool
	Cells                   []organism.Tissue
	Freed                   []uint32
	Disarmed                []uint32
	RoutesChanged           bool
	Filaments               []organism.Filament
}
