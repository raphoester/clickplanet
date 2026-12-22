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
		// Recreate the original drill's approach to Calais. Only the
		// prelude uses the old income rate. Play starts on the live scale.
		v.Rules = organism.OutbreakRules()
		v.Rules.Share *= 3.0 / 8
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
