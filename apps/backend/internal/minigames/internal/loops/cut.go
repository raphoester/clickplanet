package loops

func (b *Battle) cut(victim, by *Pilot) {
	if !victim.Alive {
		return
	}
	for _, c := range victim.Trail {
		b.trailOf[c] = 0
	}
	victim.Trail = victim.Trail[:0]
	victim.laid = 0
	victim.Alive = false
	victim.RespawnAt = b.time + b.rules.RespawnSeconds
	victim.Deaths++
	if by != victim {
		by.Kills++
	}
	home := b.homes[victim.Team]
	var lost []int
	for c := range b.owner {
		if int(b.owner[c]) != victim.Team+1 || int(b.takenBy[c]) != victim.ID+1 ||
			b.field.Distance(c, home.X, home.Y) <= home.Radius {
			continue
		}
		b.setOwner(c, 0, 0)
		lost = append(lost, c)
	}
	b.events = append(b.events, Cut{
		Pilot: victim.ID, By: by.ID, X: victim.X, Y: victim.Y, At: b.time, RespawnAt: victim.RespawnAt, Lost: lost,
	})
}
