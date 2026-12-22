package clicks

import organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"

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
