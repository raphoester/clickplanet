package planetmessage

import (
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// A dense map range and its ordered patches use the same representation.
func Occupation(d *clicks.OccupationChange, version clicks.MapVersion) *planetv1.Occupation {
	if d == nil {
		return nil
	}
	msg := &planetv1.Occupation{
		Version: Version(version), Opening: Version(d.Opening), Kind: d.Kind, Appearance: []byte(d.Appearance),
		Area: uint32(d.Area), Anchors: uint32(d.Anchors), Paused: d.Paused, Freed: d.Freed, RoutesChanged: d.RoutesChanged, Disarmed: d.Disarmed,
		AdvanceCost: uint32(d.AdvanceCost), AdvancesLeft: uint32(d.AdvancesLeft),
		Cells: make([]*planetv1.OccupiedTile, len(d.Cells)),
	}
	for i, c := range d.Cells {
		msg.Cells[i] = &planetv1.OccupiedTile{TileId: c.ID, Born: uint32(c.Born), Hp: uint32(c.HP), Open: c.Open, Appearance: []byte(c.Appearance)}
	}
	for _, l := range d.Links {
		msg.Links = append(msg.Links, &planetv1.OccupationLink{FromTile: l.From, ToTile: l.To, Remaining: uint32(l.Remaining)})
	}
	return msg
}
