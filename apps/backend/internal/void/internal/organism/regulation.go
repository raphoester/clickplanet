package organism

import "errors"

const (
	MinStrength   = 10
	MaxStrength   = 300
	WindowBeats   = 20 // 30 seconds, including the first partial window
	liftAt        = 10
	brakeAt       = 6
	maxRise       = 12
	responseBeats = 12
	restBeats     = 20
)

// Settings are absolute. Repeating an operator command cannot stack a
// multiplier, refill a heart or extend the response timer.
type Settings struct {
	Strength  int
	Automatic bool
	Contain   bool // prevent all new occupation during combat, including repairs
	Paused    bool // stop the event clock and reject strikes before payment
}

func DefaultSettings() Settings { return Settings{Strength: 100, Automatic: true} }

var ErrSettings = errors.New("strength must be 10 to 300 percent on an active outbreak")

func ValidStrength(percent int) bool {
	return percent >= MinStrength && percent <= MaxStrength
}

// At 100% the outbreak runs on its original share of world activity.
// Temporary responses affect the rate, never energy already in a heart.
func incomeMultiplier(percent int) float64 {
	return float64(percent) / 100
}

type Response string

const (
	Steady    Response = ""
	Defending Response = "defend"
	Braking   Response = "brake"
)

// Regulation is telemetry, never input from a player. All timers are in beats.
type Regulation struct {
	Settings
	Origin, Spore      uint32
	ExtraSpores        []uint32
	SporeIn, Counter   int // beats until landing and remaining counterattack beats
	Remaining, Opening int
	Reference, Change  int
	GrowthLeft         int // room for new occupation in the current rolling window
	Effective          int
	Response           Response
	Hold, Cooldown     int
	Defences, Brakes   int
}

type event struct {
	support                support
	trend                  trendWindow
	origin                 uint32
	single                 bool // one world colony, distinct from the original Channel drill
	wave                   *wave
	landings               []landing
	openingShields         map[uint32]int
	settings               Settings
	opening, initialHearts int
	windowLimit            int
	supplyRemainder        int // fraction of one transfer unit, shared cadence across all hearts
	// Samples contain the post-beat surfaces before this beat. Low water
	// marks also include losses between two beats, before any regrowth.
	history, lows    [WindowBeats]int
	reference        int
	cursor           int
	response         Response
	hold, cooldown   int
	defences, brakes int
}

func (e *event) outbreak() bool { return e.single || len(e.landings) > 0 }

func (e *event) startCombat(size, hearts int) {
	e.opening, e.initialHearts = size, hearts
	e.reference = size
	for i := range e.history {
		e.history[i], e.lows[i] = size, size
	}
	e.bound(size)
}

func (v *Invasion) Tune(s Settings) error {
	e := v.event
	if e == nil || len(v.Cells) == 0 || !ValidStrength(s.Strength) {
		return ErrSettings
	}
	if !s.Automatic {
		v.clearResponse()
	}
	if !s.Automatic || s.Contain || s.Strength != e.settings.Strength {
		e.trend.Recovery = 0
	}
	e.settings = s
	if e.wave == nil {
		e.bound(len(v.Cells))
	}
	return nil
}

func (v *Invasion) Paused() bool { return v.event != nil && v.event.settings.Paused }

func (v *Invasion) Regulation() Regulation {
	e := v.event
	if e == nil {
		return Regulation{}
	}
	r := Regulation{
		Settings: e.settings, Origin: e.origin, Opening: e.opening,
		Response: e.response, Hold: e.hold, Cooldown: e.cooldown, Effective: e.strength(), Defences: e.defences, Brakes: e.brakes,
	}
	if len(e.landings) > 0 {
		r.Spore = e.landings[0].tile
	}
	if len(e.landings) > 1 {
		r.ExtraSpores = make([]uint32, len(e.landings)-1)
		for i, l := range e.landings[1:] {
			r.ExtraSpores[i] = l.tile
		}
	}
	if v.Erupting() {
		r.Remaining = OpeningBeats - v.Beat
		if r.Spore != 0 {
			r.SporeIn = max(0, SporeBeat-v.Beat)
		}
	} else {
		if e.outbreak() && len(v.Cells) > 0 {
			r.Counter = max(0, OpeningBeats+CounterBeats-v.Beat)
		}
		r.Reference = e.reference
		r.Change = len(v.Cells) - r.Reference
		r.GrowthLeft = max(0, min(e.windowLimit-len(v.Cells), e.allowance()))
	}
	return r
}

func (v *Invasion) canOccupy() bool {
	return v.event == nil || len(v.Cells) < v.event.windowLimit
}

func (e *event) strength() int {
	strength := e.settings.Strength
	switch e.response {
	case Defending:
		strength = min(MaxStrength, strength*140/100)
	case Braking:
		strength = max(MinStrength, strength*55/100)
	}
	return e.support.adjust(strength)
}

// Slow spending from stored energy below baseline, even before fresh
// income runs out. Boosts never raise the original rolling ceiling.
func (e *event) allowance() int {
	limit := min(e.opening*maxRise/100, 60)
	if e.outbreak() && limit > 0 && e.settings.Strength < 100 {
		return max(1, limit*e.settings.Strength/100)
	}
	return limit
}

func (e *event) bound(size int) {
	low := size
	for _, n := range e.lows {
		low = min(low, n)
	}
	e.windowLimit = low + e.allowance()
	if e.settings.Contain || e.response == Braking {
		e.windowLimit = 0
	}
}

func (v *Invasion) clearResponse() {
	v.event.response, v.event.hold = Steady, 0
}

func (v *Invasion) beginBeat(size int) {
	e := v.event
	e.support.observe()
	if e.hold > 0 {
		e.hold--
		if e.hold == 0 {
			v.clearResponse()
		}
	}
	e.cooldown = max(0, e.cooldown-1)
	v.respond(size, true)
	e.bound(size)
}

// Losses can change the income rate immediately, but never refill a
// heart between strikes. Growth is evaluated only on a beat.
func (v *Invasion) respond(size int, onBeat bool) {
	e := v.event
	hearts, age := len(v.Hearts), v.Beat-OpeningBeats
	if !onBeat {
		// The strike belongs to the interval ending with the next beat.
		age++
	}
	if !e.settings.Automatic || e.cooldown > 0 || hearts == 0 {
		return
	}
	ref := e.history[e.cursor]
	// Do not make the last few tiles disproportionately hard to clear.
	// An early heart kill can be catastrophic even with little area lost.
	delta := (size - ref) * 100
	switch {
	case size*2 >= e.opening && (delta <= -liftAt*max(e.opening, ref) || (age <= WindowBeats && hearts < e.initialHearts)):
		e.response = Defending
		e.defences++
	case onBeat && delta >= brakeAt*max(e.opening, ref):
		e.response = Braking
		e.brakes++
	default:
		return
	}
	e.hold = responseBeats
	e.cooldown = responseBeats + restBeats
}

func (e *event) endBeat(before, after int) {
	// Keep the level at exactly t - 30s for the readout until the next
	// beat. Advancing the ring also prepares the next comparison.
	e.reference = e.history[e.cursor]
	e.history[e.cursor] = after
	e.lows[e.cursor] = min(before, after)
	e.cursor = (e.cursor + 1) % WindowBeats
	e.bound(after)
}
