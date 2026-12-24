package organism

// A minute of activity, sampled by pulse. A burst can heat up a place
// for one pulse, but cannot outweigh a player who stays to fight there.
const (
	activityBeats = 40
	nearBattle    = .9995 // about 200 km on Earth
	nearLanding   = .996  // about 570 km
)

type activityTrail [activityBeats][3]uint32

func (t *activityTrail) valid(last uint32) bool {
	for _, pulse := range t {
		for _, id := range pulse {
			if id > last {
				return false
			}
		}
	}
	return true
}

// ObserveSites only informs geography. It never credits a second click.
// The first slot is reserved for a real strike, including bonus damage.
// Rotate through busy samples so the last player isn't always selected.
func (v *Invasion) ObserveSites(sites []uint32, last uint32) {
	if v.motion == nil || len(sites) == 0 || v.Paused() {
		return
	}
	pulse := &v.motion.recent[v.Beat%activityBeats]
	for i := 0; i < min(len(sites), len(pulse)-1); i++ {
		id := sites[(v.Beat+i*(len(sites)/2))%len(sites)]
		if id <= last {
			pulse[i+1] = id
		}
	}
}

// Use spherical distances across the date line and near the poles.
// Count active pulses, independently of how many clicks one user spent.
func (m *migration) pressure(id uint32, radius float64) int {
	total := 0
	for _, pulse := range m.recent {
		for _, site := range pulse {
			if site != 0 && m.ground.Proximity(id, site) > radius {
				total++
				break
			}
		}
	}
	return total
}
