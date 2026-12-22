package planetmessage

import (
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// All counters are non-negative, bounded by the map, the heart capacity
// or a short timer. The stream and GetMap use the same representation.
func WorldVoid(d *clicks.VoidChange, version clicks.MapVersion) *planetv1.WorldVoid {
	if d == nil {
		return nil
	}
	msg := &planetv1.WorldVoid{
		Version: Version(version), Opening: Version(d.Opening), Origin: d.Origin, Area: uint32(d.Area), Hearts: uint32(d.Hearts),
		Spore: d.Spore, SporeInBeats: uint32(d.SporeIn), CounterattackBeats: uint32(d.Counter),
		ExtraSpores:    d.ExtraSpores,
		RemainingBeats: uint32(d.Remaining), Paused: d.Paused, Freed: d.Freed, RoutesChanged: d.RoutesChanged, Disarmed: d.Disarmed,
		Cells: make([]*planetv1.VoidCell, len(d.Cells)),
	}
	for i, c := range d.Cells {
		msg.Cells[i] = &planetv1.VoidCell{
			TileId: c.ID, Born: uint32(c.Born), Hp: uint32(c.HP), EnergyCapacity: uint32(c.Capacity), Core: c.Core, Source: c.Source,
			Gestation: uint32(c.Gestation), Dying: uint32(c.Dying), Open: c.Open, Contracting: c.Contracting,
		}
	}
	for _, l := range d.Filaments {
		msg.Filaments = append(msg.Filaments, &planetv1.VoidFilament{FromTile: l.From, ToTile: l.To, Remaining: uint32(l.Remaining)})
	}
	return msg
}
