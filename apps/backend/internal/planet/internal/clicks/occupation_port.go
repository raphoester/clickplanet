package clicks

// OccupationView has no identities. Only the first read or a lost cursor
// sends a whole board. The private checkpoint is immutable until replaced.
type OccupationView struct {
	Board                             BoardName
	Version, Opening                  MapVersion
	World, Frozen, Active, Recovering bool
	Batch, Revision                   string
	Checkpoint                        []byte
	Impacts                           []uint32
	PaidTiles                         []uint32
	Paid, PaidStrikes, Cursor         uint64
	Full                              bool
	Terrain, Changed                  []uint32
	TrapCost                          int
}

// OccupationBatch is an optimistic change to one map epoch. Only the local
// controller supplies it. No client can specify a target rule or an approach.
type OccupationBatch struct {
	Epoch                           uint32
	Base, Batch, OrderRevision      string
	Impacts                         int
	ConsumePaid, ConsumePaidStrikes uint64
	Checkpoint                      []byte
	Patch                           OccupationChange
	Approaches                      []Approach
	AllowFrozen, Recovery, Persist  bool
}

type Approach struct {
	Tile, Expected       uint32
	Reserve, Cost        int
	Intercepted, Overlay bool
}

type OccupationResult struct {
	Accepted bool
	Revision string
	Opening  MapVersion
}
