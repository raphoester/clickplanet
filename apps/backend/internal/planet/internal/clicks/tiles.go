package clicks

import (
	"errors"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type TileUpdate struct {
	Tile     uint32
	Value    string
	Previous string
	Clicked  bool
	By       cpsession.AccountID

	Shields int
}

type Blast struct {
	Tile      uint32
	CountryID string
	Point     Vec3
	Radius    float64
	Cleared   []uint32
	// Owners[i] is the flag Cleared[i] wore before the blast: Clear fills it.
	Owners []string

	Struck []uint32
	// Left[i] is the shields Struck[i] kept: Clear fills it.
	Left []int
	// StruckOwners[i] is the flag Struck[i] wore, and kept: Clear fills it.
	StruckOwners []string

	Wave *Wave
	Fish *uint64

	By string
}

// Broke is the shields Struck[i] lost: one, or what a wave's water struck there.
func (b Blast) Broke(i int) int {
	if b.Wave != nil {
		for _, hit := range b.Wave.Hits {
			if hit.Tile == b.Struck[i] {
				return hit.Struck
			}
		}
	}
	return 1
}

type Enclosure struct {
	// Separate from the inside land claims. Consumed under the tile lock
	// and omitted from the streamed fill and from the player ledger.
	Covered     []OccupationTarget
	Country     string
	ClosingTile uint32
	Wall        []uint32
	By          Payer
	Filled      []uint32
	Struck      []TileShields
}

type Change struct {
	Updates       []TileUpdate
	Version       MapVersion
	Update        *TileUpdate
	Blast         *Blast
	Enclosure     *Enclosure
	Fortification *Fortification
	KnockOut      *KnockOut
	CutOff        *CutOff
	Infection     *Infection
	Explosion     *Explosion
	Locking       *Locking
	Unlocking     *Unlocking
	Transferred   *Transferred
	// The rows the writes since the last tally changed, each whole: a flag at zero is listed.
	Tally      *Tally
	Occupation *OccupationChange
}

// Tiles holds two little-endian bytes per tile, each an index into Codes.
type DenseBatch struct {
	Version MapVersion
	// The board the batch's tiles are on: the board the map plays, read with them.
	Board BoardID
	Start uint32
	Codes []string
	Tiles []byte

	// One count per tile, in the same order as Tiles. An empty slice means all zero.
	Shields []byte

	// The flags knocked out.
	KnockedOut []string
	// The capitals the map gave its flags with no ground.
	Seats []Capital

	// The tiles of the range a live virus infects.
	Infected   []InfectedTile
	Occupation *OccupationChange
}

type TileShields struct {
	Tile    uint32
	Shields int
}

// The live map must show From, and Was too when the owner stays, so no struck shield goes back twice.
type Restoration struct {
	Tile    uint32
	From    string
	To      string
	Was     int
	Shields int
}

func (r Restoration) ShieldsBack() int {
	return r.Shields - r.Was
}

// Recolored is a tile its holder moved to another flag: Previous is the flag it wore, and it keeps its shields.
type Recolored struct {
	Tile     uint32
	Previous string
	Shields  int
}

var ErrWorldBusy = errors.New("the world is busy")
