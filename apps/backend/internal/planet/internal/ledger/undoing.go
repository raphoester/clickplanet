package ledger

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
)

// Replayed reads the world's ledger from a blank map: each event in position order, each reset and each cut.
type Replayed interface {
	Done(entry Entry) bool
	Record(entry Entry) error
	Wipe(at time.Time)
	Cut(at time.Time, board clicks.BoardID, carry Carry)
}

type Owners interface {
	Owner(tile uint32) (string, bool)
}

type LiveMap interface {
	Owners
	Shields(tile uint32) int
}

// Undoing decodes each event once, keeping the two possible owners of each tile
// together. Each history has its own erasure because a later take can cover
// different paint depending on whether the caller played.
type Undoing struct {
	caller        Caller
	replayed      clicks.Stage
	owners        map[uint32]ownership
	with, without *Erasure
	broken        *brokenShields
}

type ownership struct {
	with, without string
}

func NewUndoing(caller Caller, first clicks.Stage) *Undoing {
	return &Undoing{
		caller: caller, replayed: first, owners: map[uint32]ownership{},
		with: NewErasure(), without: NewErasure(), broken: newBrokenShields(),
	}
}

var _ Replayed = (*Undoing)(nil)

func (u *Undoing) Done(Entry) bool { return false }

// Record includes the caller even if an earlier revert forgot it, so a rerun
// gives back what the earlier one could not reach.
func (u *Undoing) Record(entry Entry) error {
	event, err := EventOf(entry)
	if err != nil || entry.Stage != u.replayed {
		return err
	}
	made := u.caller.Made(Taking{Scope: entry.Scope, Account: entry.Account})
	if entry.Forgotten && !made {
		u.with.forget(entry.Stage, event)
		u.without.forget(entry.Stage, event)
		return nil
	}

	// Other players' shield changes only matter while a shield the caller
	// struck could still be given back.
	shields := made || len(u.broken.tiles) > 0
	with := u.with.before(entry.Stage, event, shields)
	if shields {
		u.broken.record(with.apply(event), made)
	}
	var without paint
	if made {
		u.without.forget(entry.Stage, event)
	} else {
		without = u.without.before(entry.Stage, event, false)
	}

	event.Replay(func(taking Taking) {
		owners := u.owners[taking.Tile]
		if _, kept := with.previous(taking); kept {
			owners.with = taking.Country
		}
		if _, kept := without.previous(taking); kept && !made {
			owners.without = taking.Country
		}
		if owners == (ownership{}) {
			delete(u.owners, taking.Tile)
			return
		}
		u.owners[taking.Tile] = owners
	})
	return nil
}

func (u *Undoing) Wipe(time.Time) {
	clear(u.owners)
	u.with.Wipe()
	u.without.Wipe()
	u.broken.wipe()
}

func (u *Undoing) Cut(_ time.Time, board clicks.BoardID, carry Carry) {
	before := u.owners
	u.owners = map[uint32]ownership{}
	carry.Each(func(child, parent uint32) {
		if owners, held := before[parent]; held {
			u.owners[child] = owners
		}
	})
	u.replayed.Board = board
	u.with.Wipe()
	u.without.Wipe()
	u.broken.cut(carry)
}

// Restorations counts every tile the caller changed, but gives back only
// those the live map still shows as the ledger left them. A mismatched stage
// must not look like a successful empty replay, which would authorize Forget.
func (u *Undoing) Restorations(tiles LiveMap, playing clicks.Stage) ([]clicks.Restoration, int, error) {
	if u.replayed != playing {
		return nil, 0, fmt.Errorf("ledger ended on %+v, live map is %+v", u.replayed, playing)
	}
	var restorations []clicks.Restoration
	touched := 0
	for tile, owners := range u.owners {
		restoration, changed := u.restoration(tile, owners)
		if !changed {
			continue
		}
		touched++
		if owner, _ := tiles.Owner(tile); owner != restoration.From {
			continue
		}
		if restoration.From == restoration.To && tiles.Shields(tile) != restoration.Was {
			continue
		}
		restorations = append(restorations, restoration)
	}
	slices.SortFunc(restorations, func(a, b clicks.Restoration) int { return cmp.Compare(a.Tile, b.Tile) })
	return restorations, touched, nil
}

func (u *Undoing) restoration(tile uint32, owners ownership) (clicks.Restoration, bool) {
	restoration := clicks.Restoration{Tile: tile, From: owners.with, To: owners.without}
	broken, struck := u.broken.tiles[tile]
	if struck && broken.flag == owners.without {
		restoration.Shields = max(broken.without, 0)
		if owners.with == owners.without {
			restoration.Was = broken.shields
			return restoration, broken.without > broken.shields
		}
	}
	return restoration, owners.with != owners.without
}
