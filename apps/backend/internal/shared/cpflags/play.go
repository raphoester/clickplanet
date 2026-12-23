package cpflags

import "math"

// PlayRules apply to an allegiance, independently of whether that flag can
// own land. The zero value is ordinary play. A rate only scales the account's
// own refill. Action costs and shared network limits are separate.
type PlayRules struct {
	NoBonuses, NoMissions, NoStakes bool
	RefillMultiplier                float64
	Temporary                       bool
}

// A temporary flag can be worn and have a room without ever appearing in
// the list of countries a caller may pledge, buy or score for.
var playRules = map[string]PlayRules{
	"void": {Temporary: true, NoBonuses: true, NoMissions: true, NoStakes: true},
}

func RulesFor(code string) PlayRules {
	return playRules[code]
}

// The usual case needs no extra country lookup on a bonus or a private read.
func CountryBonusRestrictions() bool {
	for _, rules := range playRules {
		if !rules.Temporary && rules.NoBonuses {
			return true
		}
	}
	return false
}

func (r PlayRules) Refill() float64 {
	if r.RefillMultiplier > 0 && !math.IsInf(r.RefillMultiplier, 1) {
		return r.RefillMultiplier
	}
	return 1
}

// DisplayCodes is for public presence only. It grants no room or play rights.
type DisplayCodes struct{}

func (DisplayCodes) CheckCountry(code string) bool {
	return RulesFor(code).Temporary || (Codes{}).CheckCountry(code)
}
