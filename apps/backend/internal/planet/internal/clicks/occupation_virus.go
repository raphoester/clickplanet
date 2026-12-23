package clicks

import "slices"

// A virus aimed at the occupation can only spread along exposed cover.
// Each live seed infects a neighbour, or bites its own cell again
// if surrounded. No dose ever takes the flag under the infection.
func (c Contagion) spreadOccupation(tiles Infecting, v Virus, from uint32) Virus {
	var targets []uint32
	for _, id := range c.ground.Neighbours(from) {
		if _, ok := tiles.OccupationTarget(id); ok && !tiles.Seeded(id) {
			targets = append(targets, id)
		}
	}
	if len(targets) > 0 {
		return v.colonise(tiles, targets[c.pick(len(targets))])
	}
	if _, ok := tiles.OccupationTarget(from); ok {
		tiles.HitOccupation(from)
		v.infections++
	}
	return v
}

func (v Virus) colonise(tiles Infecting, id uint32) Virus {
	tiles.HitOccupation(id)
	v.infections++
	v.infected = append(slices.Clone(v.infected), id)
	return v
}
