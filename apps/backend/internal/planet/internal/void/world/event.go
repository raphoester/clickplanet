// Package world binds the invasion to Planet's in-memory board. It has no
// timer or second lock. The owner of the map calls every operation under the
// same lock used to read the underlying tiles, pay and publish a change.
package world

import (
	"errors"
	"fmt"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/shoreline"
)

// Board is a view of one world epoch. A reset or board switch
// discards the whole instance. Read must not try to take the map lock again.
type Board struct {
	Stage  clicks.Stage
	Epoch  uint32
	Ground *clicks.Ground
	Read   func(uint32) clicks.TileSnapshot
	// Additional exclusions known to the host, such as a recent claim
	// or a seat assigned to a flag after this board was built.
	Protected func(uint32) bool
	// Armed sites cannot host the initial wave. Only Intercept mutates
	// the board, once a paid advance actually reaches the site.
	Armed  func(uint32) bool
	Defend func(tile uint32, reserve int) (bool, int)
	chart  []organism.Passage
}

func (b Board) Neighbours(id uint32) []uint32 { return b.Ground.Geography().Neighbours(id) }
func (b Board) Passages() []organism.Passage  { return b.chart }

type sitePolicy int

const (
	unprotected sitePolicy = iota
	openingOverlay
	paidAdvance
)

func (b Board) Site(id uint32) organism.Site { return b.site(id, unprotected) }

func (b Board) CombatSite(id uint32) organism.Site {
	if b.Defend == nil {
		return b.Site(id)
	}
	return b.site(id, paidAdvance)
}

// The founding wave covers existing shields without spending or removing
// them. CombatSite and Intercept still use the ordinary paid defences.
type openingBoard struct{ Board }

func (b openingBoard) Site(id uint32) organism.Site { return b.site(id, openingOverlay) }
func (b openingBoard) OpeningShields(id uint32) int { return b.Read(id).Shields }

func (b Board) Intercept(id uint32, reserve int) (bool, int) {
	if b.Defend == nil {
		return false, 0
	}
	return b.Defend(id, reserve)
}

func (b Board) site(id uint32, policy sitePolicy) organism.Site {
	if id == 0 || id > b.Ground.Tiles() || b.Ground.Capitals().Is(id) || (b.Protected != nil && b.Protected(id)) {
		return organism.Protected
	}
	t := b.Read(id)
	switch {
	case t.ID != id || t.Lock != clicks.NoLock:
		return organism.Protected
	case policy == unprotected && t.Shields > 0:
		return organism.Protected
	case policy != paidAdvance && b.Armed != nil && b.Armed(id):
		return organism.Protected
	case t.Owner == "":
		return organism.Vacant
	default:
		return organism.Settled
	}
}

var (
	ErrBoard   = errors.New("invasion needs one world board and epoch")
	ErrRunning = errors.New("an invasion is already running")
	ErrVersion = errors.New("invasion needs a fresh opening version")
)

// Front keeps the activity history even between two manual launches. The
// start version identifies an event without a second global version counter.
type Front struct {
	board              Board
	upgrade, rollback  organism.CrossingMap
	continents         func() []uint32
	rules              organism.Rules
	history            organism.Activity
	opening            clicks.MapVersion
	invasion           *organism.Invasion
	hits               int
	strikes, liberated uint64
}

func New(board Board, rules organism.Rules) (*Front, error) {
	if board.Stage.Map != clicks.World || board.Stage.Board <= 0 || board.Epoch == 0 || board.Ground == nil || board.Read == nil {
		return nil, ErrBoard
	}
	board.chart = shoreline.Chart(board.Ground, nil)
	upgrade, rollback := organism.CrossingMaps(shoreline.OriginalChart(board.Ground), board.chart)
	return &Front{
		upgrade: upgrade, rollback: rollback,
		board: board, rules: rules, history: organism.Activity{Average: rules.Typical},
		continents: sync.OnceValue(func() []uint32 { return continents(board.Ground) }),
	}, nil
}

func (f *Front) Start(at clicks.MapVersion, seeds ...uint32) error {
	return f.start(at, organism.Start, seeds)
}

// StartMature uses exactly the campaign opening, respecting this map's
// protected sites. A rejected opening publishes no occupation.
func (f *Front) StartMature(at clicks.MapVersion, seeds ...uint32) error {
	return f.start(at, organism.StartMature, seeds)
}

// Erupt selects a second continent from the current board.
func (f *Front) Erupt(at clicks.MapVersion, centre uint32) error {
	return f.erupt(at, centre, 0, false)
}

func (f *Front) erupt(at clicks.MapVersion, centre, spore uint32, single bool, extra ...uint32) error {
	return f.start(at, func(_ organism.Ground, r organism.Rules, _ ...uint32) (*organism.Invasion, error) {
		g := openingBoard{f.board}
		if single {
			return organism.EruptSingle(g, r, centre)
		}
		if spore == 0 {
			var auto siteSearch
			spore = auto.choose(f, centre, nil, 1).tile
		}
		if !f.across(centre, spore) {
			return nil, organism.ErrFootprint
		}
		return organism.Erupt(g, r, centre, spore, extra...)
	}, nil)
}

func (f *Front) Tune(opening clicks.MapVersion, settings organism.Settings) error {
	if !f.Active() || opening != f.opening {
		return ErrVersion
	}
	if err := f.invasion.Tune(settings); err != nil {
		return fmt.Errorf("tune invasion: %w", err)
	}
	return nil
}

type launch func(organism.Ground, organism.Rules, ...uint32) (*organism.Invasion, error)

func (f *Front) start(at clicks.MapVersion, begin launch, seeds []uint32) error {
	if f.Active() {
		return ErrRunning
	}
	if at.Epoch != f.board.Epoch || at.Seq <= f.opening.Seq {
		return ErrVersion
	}
	rules := f.rules
	rules.Typical = f.history.Average
	v, err := begin(f.board, rules, seeds...)
	if err != nil {
		return fmt.Errorf("start invasion: %w", err)
	}
	v.Activity = f.history
	f.invasion, f.opening = v, at
	return nil
}

func (f *Front) Active() bool           { return f.invasion != nil && len(f.invasion.Cells) > 0 }
func (f *Front) Covered(id uint32) bool { return f.Active() && f.invasion.Cells[id] != nil }

// Stop reveals every underlying claim without manufacturing any takes.
// A delayed stop for a previous event cannot end the next one.
func (f *Front) Stop(opening clicks.MapVersion) bool {
	if !f.Active() || opening != f.opening {
		return false
	}
	f.invasion = nil
	return true
}

// Beat consumes each paid world click once. Ordinary clicks arrive as a
// count. Accepted strikes are already counted by Strike.
func (f *Front) Beat(otherClicks int) {
	clicks := max(0, otherClicks) + f.hits
	f.hits = 0
	if !f.Active() {
		f.history.Observe(clicks)
		return
	}
	f.invasion.Step(clicks)
	f.history = f.invasion.Activity
}

// Target is carried from the map read to the strike. A new growth on the
// same tile is a different target, even within the same invasion.
type Target = clicks.VoidTarget

// Snapshot is copied under the map lock. Only the envelope needs to be
// stamped with the current publication version by the host.
type Snapshot struct {
	Opening clicks.MapVersion
	organism.View
}

func (f *Front) Snapshot() Snapshot {
	s := Snapshot{Opening: f.opening}
	if f.Active() {
		s.View = f.invasion.View()
	}
	return s
}

func (f *Front) Target(id uint32) (Target, bool) {
	if !f.Covered(id) || !f.invasion.Exposed(id) {
		return Target{}, false
	}
	return Target{Opening: f.opening, Tile: id, Born: f.invasion.Cells[id].Born}, true
}

// EnclosedTarget is for a server-discovered pocket only. A complete
// wall can reach buried tissue during combat, including a sealed heart.
func (f *Front) EnclosedTarget(id uint32) (Target, bool) {
	if !f.Covered(id) || f.invasion.Erupting() || f.invasion.Paused() {
		return Target{}, false
	}
	return Target{Opening: f.opening, Tile: id, Born: f.invasion.Cells[id].Born}, true
}

func (f *Front) Enclose(want Target) organism.Impact {
	if current, ok := f.EnclosedTarget(want.Tile); !ok || current != want {
		return organism.Impact{}
	}
	return f.record(f.invasion.Enclose(want.Tile))
}

// The host supplies the ordinary click bucket after session and refusal
// checks. This path never falls through to a claim if the target has gone.
func (f *Front) Strike(want Target, debit func() bool) organism.Impact {
	if current, ok := f.Target(want.Tile); !ok || current != want || debit == nil || !debit() {
		return organism.Impact{}
	}
	f.hits++
	return f.Impact(want.Tile)
}

// Impact applies a single unit of damage. A bonus can deal many impacts
// without inflating the human activity that feeds the next pulse.
func (f *Front) Impact(id uint32) organism.Impact {
	if !f.Active() {
		return organism.Impact{}
	}
	return f.record(f.invasion.Strike(id))
}

func (f *Front) record(impact organism.Impact) organism.Impact {
	if impact.Hit {
		f.strikes++
	}
	if impact.Liberated {
		f.liberated++
	}
	return impact
}
