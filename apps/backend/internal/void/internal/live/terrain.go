package live

import (
	"fmt"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpterrain"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
)

const (
	settled = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_SETTLED)
	blocked = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_BLOCKED)
	mined   = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_MINE)
	trapped = uint32(planetv1.TerrainAttribute_TERRAIN_ATTRIBUTE_TRAP)
)

// The immutable geometry is shared. Only packed facts needed for site
// selection cross the wire. No call to Planet happens while simulating.
type terrain struct {
	ground   *cpterrain.Ground
	sites    []uint32
	cursor   uint64
	cost     uint32
	attempts []*planetv1.Approach
}

func (t *terrain) read(id uint32) world.TileSnapshot {
	v := t.sites[id]
	return world.TileSnapshot{ID: id, Settled: v&settled != 0, Locked: v&blocked != 0, Shields: int(v >> 4)}
}

func (t *terrain) armed(id uint32) bool { return t.sites[id]&(mined|trapped) != 0 }

// Predict an interception. Planet validates the site and cost before it
// touches a shield, a mine, or a trap. An abandoned plan has no effects.
func (t *terrain) defend(id uint32, reserve int) (bool, int) {
	v := t.sites[id]
	if v>>4 == 0 && !t.armed(id) {
		return false, 0
	}
	lost := 0
	if v>>4 == 0 && v&trapped != 0 {
		lost = min(int(t.cost), reserve)
	}
	t.attempts = append(t.attempts, &planetv1.Approach{TileId: id, Expected: v, Reserve: uint32(reserve), Cost: uint32(lost), Intercepted: true})
	return true, lost
}

func (t *terrain) update(v *planetv1.ReadOccupationResponse) error {
	t.attempts = nil
	t.cost = v.GetTrapCost()
	if v.GetCursor() == 0 {
		return nil
	}
	if v.GetFull() {
		if len(v.GetTerrain()) != int(t.ground.Tiles())+1 {
			return fmt.Errorf("wrong terrain size for %q", t.ground.Name())
		}
		t.sites = v.GetTerrain()
	} else {
		if t.cursor == 0 || len(v.GetChanged()) != len(v.GetTerrain()) {
			return fmt.Errorf("missing terrain cursor for %q", t.ground.Name())
		}
		for i, id := range v.GetChanged() {
			if id == 0 || id > t.ground.Tiles() {
				return fmt.Errorf("unknown terrain tile %d", id)
			}
			t.sites[id] = v.GetTerrain()[i]
		}
	}
	t.cursor = v.GetCursor()
	return nil
}

// While offline, a liberated tile can be locked or mined before restart.
// Its old cover still belongs to the checkpoint until its lethal impact
// is replayed. Restore only those sites as they were before the release.
func (t *terrain) restore(f *world.Front, v *planetv1.ReadOccupationResponse) (world.State, error) {
	var committed world.State
	if len(v.GetCheckpoint()) != 0 {
		data, err := world.Decode(v.GetCheckpoint())
		if err != nil {
			return world.State{}, fmt.Errorf("decode private checkpoint: %w", err)
		}
		committed = data
	}
	current := make(map[uint32]uint32)
	for _, entry := range v.GetImpacts() {
		id := entry &^ advanceBit
		if id == 0 || id > t.ground.Tiles() {
			return world.State{}, fmt.Errorf("invalid impact tile %d", id)
		}
		if _, ok := current[id]; !ok {
			current[id] = t.sites[id]
			t.sites[id] &= settled
		}
	}
	err := f.Rewind(committed, version(v.GetOpening()))
	for id, site := range current {
		t.sites[id] = site
	}
	if err != nil {
		return world.State{}, fmt.Errorf("restore Void: %w", err)
	}
	return committed, nil
}
