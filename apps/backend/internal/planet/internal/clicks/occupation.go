package clicks

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

// OccupationStrikes groups the direct hits saved with one world checkpoint.
type OccupationStrikes struct {
	Batch uuid.UUID
	Hits  map[cpsession.AccountID]int64
}

func (s *OccupationStrikes) Add(account cpsession.AccountID) {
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
func (s *OccupationStrikes) Retry(failed OccupationStrikes) {
	if len(failed.Hits) == 0 {
		return
	}
	for account, hits := range s.Hits {
		failed.Hits[account] += hits
	}
	*s = failed
}

// OccupationTarget identifies one generation on a tile. Reoccupying it
// cannot turn a delayed hit into a hit against its replacement.
type OccupationTarget struct {
	Opening MapVersion
	Tile    uint32
	Born    int
}

// SpreadAim records the covered part of a disc. A zero target means
// protected cover: neither a strike nor a land claim is permitted.
type SpreadAim map[uint32]OccupationTarget

var ErrOccupationTarget = errors.New("the occupied tile is gone or protected")

// An advance is decided under the map lock. Its receipt can reach a player
// before the stream, and only speaks for the tiles named in the patch.
type Advance struct {
	Result  AdvanceResult
	Version MapVersion
	Patch   *OccupationChange
	Sprung  *TrapSnapshot
}

type AdvanceResult uint8

const (
	AdvancePlaced AdvanceResult = iota + 1
	AdvanceShield
	AdvanceDefence
	AdvanceWait
	AdvanceCleared
	AdvanceBlocked
	AdvanceCovered
	AdvanceDetached
	AdvanceLimit
)

// Support is local to this opening. A returned player still has a switching
// deadline, but no special powers or price. The country pledge never moves.
type Support struct {
	Opening      MapVersion
	Flag         string
	Supporting   bool
	ChangeableAt time.Time
	Cost         int
}

type SupportReader interface {
	SupportOf(account string) Support
}

// OccupiedTile hides an underlying claim. The occupant supplies resistance
// and a local rule for direct hits. The server counts neighbours at impact.
// Appearance is opaque to Planet and immutable across published patches.
type OccupiedTile struct {
	ID                       uint32
	Born, HP, MaxNeighbours  int
	Anchor, Open, Enclosable bool
	Appearance               string
}

type OccupationLink struct {
	From, To  uint32
	Remaining int
}

// OccupationChange is either a map range or an ordered patch. Area zero
// clears the overlay. No player or flag is attached to the overlay itself.
type OccupationChange struct {
	Opening                                      MapVersion
	Kind, Appearance                             string
	Area, Anchors                                int
	Paused, Protected                            bool
	AdvanceCost, AdvancesLeft, AdvanceGeneration int
	Cells                                        []OccupiedTile
	Freed, Disarmed                              []uint32
	RoutesChanged                                bool
	Links                                        []OccupationLink
}
