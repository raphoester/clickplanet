package organism

// Capacity measures the physical muscle. Experience belongs to the individual
// heart, including after a cut, supply reassignment, or a successful birth.
const (
	firstLevel = 1
	broodLevel = 2
	seaLevel   = 3
	aidLevel   = 4
	seedLevel  = 5
)

// A heart must sustain an increasingly large local supply. Above each
// threshold every tile contributes one point per active beat, up to the
// size of a full nursery. A cut pauses progress and never rolls it back.
func nextLevel(level int) (tiles, cost int) {
	switch level {
	case firstLevel:
		return 105, 2000
	case broodLevel:
		return 130, 14000
	case seaLevel:
		return 165, 11000
	case aidLevel:
		return 180, 30000
	default:
		return 0, 0
	}
}

// Short teaching encounters have their own preset capabilities. Every
// outbreak uses the same unlocks, including practice on a cropped map.
func (v *Invasion) tracksLevels() bool {
	return v.event != nil && v.event.outbreak()
}

func (v *Invasion) canUse(h *Heart, level int) bool {
	return h != nil && (!v.tracksLevels() || h.Level >= level)
}

func (v *Invasion) advanceLevels(groups []*basin) {
	if !v.tracksLevels() || v.Beat <= OpeningBeats+CounterBeats || v.Power <= 0 ||
		v.event.settings.Contain || v.event.settings.Paused {
		return
	}
	for _, g := range groups {
		h := g.heart
		floor, cost := nextLevel(h.Level)
		if cost == 0 || g.territory() < floor || h.Reserve <= 0 {
			continue
		}
		h.Experience += min(nurserySize, g.territory())
		if h.Experience >= cost {
			h.Level++
			h.Experience = 0
		}
	}
}

// HeartsByLevel counts the current population on demand. Neither the
// map patch nor the checkpoint has to keep a second tally up to date.
func (v *Invasion) HeartsByLevel() []uint32 {
	if !v.tracksLevels() || len(v.Hearts) == 0 {
		return nil
	}
	counts := make([]uint32, seedLevel)
	for _, h := range v.Hearts {
		counts[h.Level-firstLevel]++
	}
	return counts
}

// Quantise only the public progress to avoid publishing every heart on
// every beat. The checkpoint stores the exact progress between unlocks.
func (v *Invasion) development(h *Heart) Development {
	if !v.tracksLevels() {
		return Development{}
	}
	tiles, cost := nextLevel(h.Level)
	d := Development{Level: uint8(h.Level), NextLevelTiles: uint8(tiles)}
	if cost != 0 {
		d.LevelProgress = uint8((h.Experience * 20 / cost) * 5)
	}
	return d
}

func (h *Heart) validLevel() bool {
	_, cost := nextLevel(h.Level)
	return h.Level >= firstLevel && h.Level <= seedLevel && h.Experience >= 0 &&
		(h.Experience < cost || h.Level == seedLevel && h.Experience == 0)
}
