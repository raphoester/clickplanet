package organism

import "errors"

var ErrMatureSite = errors.New("a mature heart needs two intact rings and at least 37 supplied tiles")

// StartMature opens an established front, as used in the campaign trials.
// Each chosen heart has two core rings and can reach up to seven rings in
// total. The host chooses the centres once. Attendance never adds a heart.
func StartMature(ground Ground, r Rules, seeds ...uint32) (*Invasion, error) {
	v, err := Start(ground, r, seeds...)
	if err != nil {
		return nil, err
	}
	// Grow all openings together, in the same tie order as the next beat.
	// A lock or recent claim stops the flood. Unreachable sites stay free.
	const radius = 7
	var edge []uint32
	sizes := make(map[uint32]int, len(seeds))
	for _, root := range v.Centres() {
		edge = append(edge, ground.Neighbours(root)...)
		sizes[root] = 7
	}
	for ring := 2; ring <= radius; ring++ {
		var next []uint32
		for _, id := range edge {
			root := v.Cells[id].Source
			for _, t := range ground.Neighbours(id) {
				if t == 0 || v.Cells[t] != nil || ground.Site(t) == Protected {
					continue
				}
				v.Cells[t] = &Cell{HP: Armor, Source: root, Hit: -2}
				next = append(next, t)
				sizes[root]++
			}
		}
		edge = next
	}
	for _, root := range v.Centres() {
		if sizes[root] < matureSize || !v.fullRing(root) {
			return nil, ErrMatureSite
		}
		h := v.Hearts[root]
		h.Mature = true
		h.Reserve = h.emergency()
		v.markCore(h)
	}
	return v, nil
}
