package lab

import (
	"fmt"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
)

// Rehearse a real eruption inland from Calais. Let five players spend
// elsewhere until the organism has actually grown and paid for a crossing.
// Keep its reserves, losses and rolling growth window. Only the player's
// clock and the activity sample start fresh when control changes hands.
func channel(a *Area, r organism.Rules) (*organism.Invasion, error) {
	for _, strip := range a.Chart {
		if len(strip) != organism.MaxFilaments {
			continue
		}
		calais, dover := a.tile(strip[0][0]), a.tile(strip[0][1])
		if calais.Flag != "fr" || dover.Flag != "gb" {
			continue
		}
		v, err := organism.EruptLocal(protectedArea{a}, r, a.nearest(calais.X+3, calais.Y+13))
		if err != nil {
			return nil, fmt.Errorf("erupt near Calais: %w", err)
		}
		// Keep the prelude at baseline so every drill begins with the
		// same fully paid volley, regardless of the requested income.
		v.Rules = organism.OutbreakRules()
		for range 300 {
			v.Step(3)
			for _, l := range v.Filaments() {
				if l.From == calais.ID && l.To == dover.ID && l.Remaining == organism.TravelBeats {
					v.Activity = organism.Activity{Average: r.Typical}
					v.Rules = r
					return v, nil
				}
			}
		}
	}
	return nil, ErrOptions
}
