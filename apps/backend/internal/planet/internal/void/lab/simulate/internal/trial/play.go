package trial

import (
	"fmt"
	"iter"
	"time"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

type Result struct {
	lab.Options
	lab.Counts
	Limit                                  int
	Duration                               time.Duration
	Initial, Final, Peak, Hearts, Births   int
	InitialHearts                          int
	StartUnits, FinalUnits                 int
	Rules                                  organism.Rules
	Regulation                             organism.Regulation
	FirstLoss, FirstResponse               time.Duration
	Early, MaxRise                         int
	InitialStrength, RetuneAfter, RetuneTo int
	Retuned                                bool
	coast                                  *channel
}

func (p Plan) Play(board *lab.Area) iter.Seq2[Result, error] {
	return func(yield func(Result, error) bool) {
		for _, pattern := range p.Patterns {
			for _, style := range p.Tactics {
				for _, n := range p.Players {
					for _, effort := range p.Efforts {
						for j := range p.Runs {
							opts := lab.Options{Scenario: p.Scenario, Opening: p.Opening, Pattern: pattern, Tactics: style, Others: n, Effort: effort, Seed: uint64(p.Seed + j)}
							result, err := p.match(board, opts)
							if !yield(result, err) || err != nil {
								return
							}
						}
					}
				}
			}
		}
	}
}

func (p Plan) match(board *lab.Area, o lab.Options) (Result, error) {
	m, err := lab.New(board, o, p.Rules)
	if err != nil {
		return Result{}, fmt.Errorf("%s %s %s: %w", o.Scenario, o.Pattern, o.Tactics, err)
	}
	r := Result{
		Options: o, Limit: p.Seconds, Rules: p.Rules, Initial: m.Started, Peak: m.Started,
		InitialHearts: len(m.Void.Hearts), StartUnits: units(m.Void),
	}
	if o.Scenario == lab.Channel {
		r.coast = observeDeparture(m)
	}
	if o.Scenario.Regulated() {
		r.InitialStrength, r.RetuneAfter, r.RetuneTo = p.Settings.Strength, p.RetuneAfter, p.RetuneTo
		if err := m.Void.Tune(p.Settings); err != nil {
			return Result{}, fmt.Errorf("configure event: %w", err)
		}
	}
	var history [organism.WindowBeats]int
	openingTicks := 0
	if m.Void.Erupting() {
		openingTicks = organism.OpeningBeats * lab.TicksPerBeat
	} else {
		for i := range history {
			history[i] = m.Started
		}
	}
	for range time.Duration(p.Seconds) * time.Second / lab.Tick {
		if !m.Active() {
			break
		}
		m.Advance()
		r.Peak = max(r.Peak, len(m.Void.Cells))
		if o.Scenario.Regulated() && !m.Void.Erupting() {
			age := m.Ticks - openingTicks
			if age == 0 {
				r.Initial, r.InitialHearts, r.StartUnits = m.Started, len(m.Void.Hearts), units(m.Void)
				for i := range history {
					history[i] = m.Started
				}
			}
			elapsed := time.Duration(age) * lab.Tick
			// A late order can only affect the tissue that survived. A run
			// already lost is still part of the measured outcome.
			if r.RetuneAfter > 0 && elapsed == time.Duration(r.RetuneAfter)*time.Second && m.Active() {
				next := p.Settings
				next.Strength = r.RetuneTo
				if err := m.Void.Tune(next); err != nil {
					return Result{}, fmt.Errorf("change power: %w", err)
				}
				r.Retuned = true
			}
			if m.Players.Kills > 0 && r.FirstLoss == 0 {
				r.FirstLoss = elapsed
			}
			if elapsed <= 30*time.Second {
				r.Early = len(m.Void.Cells)
			}
			if r.FirstResponse == 0 && m.Void.Regulation().Response != organism.Steady {
				r.FirstResponse = elapsed
			}
			if age%lab.TicksPerBeat == 0 {
				if r.coast != nil {
					r.coast.observe(m)
				}
				for _, n := range history {
					r.MaxRise = max(r.MaxRise, len(m.Void.Cells)-n)
				}
				history[(age/lab.TicksPerBeat)%len(history)] = len(m.Void.Cells)
			}
		}
	}
	r.Counts = m.Players
	r.Duration = time.Duration(m.Ticks) * lab.Tick
	r.Final, r.Hearts = len(m.Void.Cells), len(m.Void.Hearts)
	r.Births = r.Hearts + r.Kills - r.InitialHearts
	r.FinalUnits = units(m.Void)
	r.Regulation = m.Void.Regulation()
	if r.coast != nil {
		r.coast.britishFinal = m.Occupied()["gb"]
	}
	return r, nil
}

func units(v *organism.Invasion) int {
	hp := v.SeaEnergy()
	for _, c := range v.Cells {
		hp += c.HP + c.Sap + c.Investment
	}
	for _, h := range v.Hearts {
		hp += h.Reserve
	}
	return hp
}
