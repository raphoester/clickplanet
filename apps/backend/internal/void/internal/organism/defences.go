package organism

import "github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"

// Defended ground distinguishes scouting from physical contact. Opening
// sites and checkpoint validation still use the stricter Ground.Site.
type defences interface {
	CombatSite(tile uint32) Site
	Intercept(tile uint32, reserve int) (blocked bool, lost int)
}

func (v *Invasion) site(id uint32) Site {
	if v.blocked.Contains(id) || v.motion != nil && v.motion.division.Vacated[id] > v.Beat {
		return Protected
	}
	if g, ok := v.ground.(defences); ok {
		return g.CombatSite(id)
	}
	return v.ground.Site(id)
}

// enter is called only after paying for a real advance. A defence holds
// its tile for the rest of the beat, even against a second chamber.
func (v *Invasion) enter(id uint32, cell *Cell, payer *Heart) bool {
	if v.blocked.Contains(id) {
		return false
	}
	if g, ok := v.ground.(defences); ok {
		reserve := 0
		if payer != nil {
			reserve = payer.Reserve
		}
		if blocked, lost := g.Intercept(id, reserve); blocked {
			if payer != nil && lost > 0 {
				v.drain(payer, lost)
			}
			if v.blocked == nil {
				v.blocked = cpcolls.NewSet[uint32]()
			}
			v.blocked.Add(id)
			return false
		}
	}
	v.Cells[id] = cell
	return true
}
