package live

import (
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	voidv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/void/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/organism/world"
	"github.com/raphoester/clickplanet.lol-backend/internal/void/internal/voidv1controller/voidmessage"
)

func version(v *planetv1.MapVersion) world.MapVersion {
	return world.MapVersion{Epoch: v.GetEpoch(), Seq: v.GetSeq()}
}

// Projection keeps the last accepted surface, updated by confirmed hits.
// It exists only to send changes. The organism owns all gameplay decisions.
type projection struct {
	cells  map[uint32]organism.Tissue
	routes []organism.Filament
}

func (p *projection) apply(d world.Change) {
	if d.Area == 0 {
		*p = projection{}
		return
	}
	if p.cells == nil {
		p.cells = make(map[uint32]organism.Tissue, d.Area)
	}
	for _, id := range d.Freed {
		delete(p.cells, id)
	}
	for _, cell := range d.Cells {
		p.cells[cell.ID] = cell
	}
	if d.RoutesChanged {
		p.routes = d.Filaments
	}
}

const advanceBit = uint32(planetv1.OccupationImpact_OCCUPATION_IMPACT_ADVANCE)

func (p *projection) replay(f *world.Front, ids []uint32) error {
	for _, entry := range ids {
		id := entry &^ advanceBit
		if entry&advanceBit != 0 {
			if !f.ReplayAdvance(id) {
				return fmt.Errorf("checkpoint refused committed advance at %d", id)
			}
			// The board already published a plain one-layer cell. Send its
			// assigned source and any other changes on the next proposal.
			_, _, born := f.Advances()
			p.cells[id] = organism.Tissue{ID: id, HP: 1, Born: born}
			continue
		}
		r := f.Replay(id)
		if !r.Hit {
			return fmt.Errorf("checkpoint refused committed impact at %d", id)
		}
		cell := p.cells[id]
		if r.Liberated {
			if cell.HP != 1 {
				return fmt.Errorf("unexpected release at %d", id)
			}
			delete(p.cells, id)
			p.routes = slices.DeleteFunc(p.routes, func(l organism.Filament) bool { return l.From == id || l.To == id })
		} else {
			if cell.HP <= 1 {
				return fmt.Errorf("resistance diverged at %d", id)
			}
			cell.HP--
			p.cells[id] = cell
		}
	}
	return nil
}

// The organism communicates one local access rule per changed site.
// A coastal edge has at most five neighbours, including when all are
// covered. A heart can only be hit directly after the last neighbour falls.
func rule(c organism.Tissue) *planetv1.CoverRule {
	r := &planetv1.CoverRule{TileId: c.ID, MaxNeighbours: 5, Anchor: c.Core == c.ID, Enclosable: true}
	if r.Anchor {
		r.MaxNeighbours = 0
	}
	return r
}

var seedBlocks = [...]voidv1.SeedBlock{
	organism.SeedReady:      voidv1.SeedBlock_SEED_BLOCK_UNSPECIFIED,
	organism.SeedMaturity:   voidv1.SeedBlock_SEED_BLOCK_MATURITY,
	organism.SeedCompanion:  voidv1.SeedBlock_SEED_BLOCK_COMPANION,
	organism.SeedLocalBirth: voidv1.SeedBlock_SEED_BLOCK_LOCAL_BIRTH,
	organism.SeedRecovery:   voidv1.SeedBlock_SEED_BLOCK_RECOVERY,
	organism.SeedCover:      voidv1.SeedBlock_SEED_BLOCK_COVER,
	organism.SeedHelpers:    voidv1.SeedBlock_SEED_BLOCK_HELPERS,
}

func (l *Loop) proposal(d world.Change, recovery bool) (*planetv1.ApplyOccupationRequest, error) {
	var window *voidv1.SeedWindow
	if w := d.SeedWindow; w.MinimumTiles > 0 {
		window = &voidv1.SeedWindow{
			MinimumTiles: uint32(w.MinimumTiles), WaitBeats: uint32(w.Wait),
			Suspended: w.Suspended, ChargingTile: w.Charging,
			ColonyTiles: uint32(w.ColonyTiles), JourneyBeats: uint32(w.JourneyBeats), LandedFrom: w.LandedFrom,
		}
	}
	appearance, err := proto.Marshal(&voidv1.Outbreak{
		Migration: voidmessage.Migration(d.Migration), Colonies: d.Colonies, SeedWindow: window,
		Origin: d.Origin, RemainingBeats: uint32(d.Remaining), Spore: d.Spore,
		SporeInBeats: uint32(d.SporeIn), CounterattackBeats: uint32(d.Counter), ExtraSpores: d.ExtraSpores,
	})
	if err != nil {
		return nil, fmt.Errorf("encode outbreak: %w", err)
	}
	p := &planetv1.Occupation{
		Kind: "void", Appearance: appearance, Area: uint32(d.Area), Anchors: uint32(d.Hearts),
		Paused: d.Paused, Freed: d.Freed, RoutesChanged: d.RoutesChanged, Cells: make([]*planetv1.OccupiedTile, len(d.Cells)),
	}
	msg := &planetv1.ApplyOccupationRequest{
		Patch: p, Protected: l.front.Protected(), Recovery: recovery,
		Rules: make([]*planetv1.CoverRule, len(d.Cells)), Approaches: l.board.attempts,
	}
	cost, left, generation := l.front.Advances()
	p.AdvanceCost, p.AdvancesLeft, msg.AdvanceGeneration = uint32(cost), uint32(left), uint32(generation)
	for i, c := range d.Cells {
		body, err := proto.Marshal(&voidv1.Tissue{
			Core: c.Core, Source: c.Source, Gestation: uint32(c.Gestation),
			SeedBlock: seedBlocks[c.SeedBlock], MovedFrom: c.MovedFrom,
			Dying: uint32(c.Dying), EnergyCapacity: uint32(c.Capacity), Contracting: c.Contracting,
			Nursery: c.Nursery, Budding: c.Budding, Seeding: c.Seeding, Aided: c.AidFrom != 0,
			AidFrom: c.AidFrom, RemoteAid: c.RemoteAid,
			NextLevelBeats: uint32(c.NextLevelBeats), LevelHeld: c.LevelHeld,
			Level: uint32(c.Level), LevelProgress: uint32(c.LevelProgress), NextLevelTiles: uint32(c.NextLevelTiles),
		})
		if err != nil {
			return nil, fmt.Errorf("encode tissue: %w", err)
		}
		p.Cells[i] = &planetv1.OccupiedTile{TileId: c.ID, Born: uint32(c.Born), Hp: uint32(c.HP), Appearance: body}
		msg.Rules[i] = rule(c)
		if _, old := l.visible.cells[c.ID]; !old && !recovery {
			expected := l.board.sites[c.ID]
			msg.Approaches = append(msg.Approaches, &planetv1.Approach{TileId: c.ID, Expected: expected, Overlay: expected>>4 != 0})
		}
	}
	for _, r := range d.Filaments {
		p.Links = append(p.Links, &planetv1.OccupationLink{FromTile: r.From, ToTile: r.To, Remaining: uint32(r.Remaining)})
	}
	return msg, nil
}
