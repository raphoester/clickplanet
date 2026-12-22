package rehearsal

import (
	"errors"

	organism "github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/void/lab"
)

const maxPlayers = 100

var (
	ErrClosed  = errors.New("no practice with this invitation")
	ErrFull    = errors.New("this practice group is full")
	ErrSession = errors.New("a practice player needs a session")
)

// The invitation is separate from the operator's revision. This room
// knows no durable player identity after the event. A private balance uses
// tenths of a click. The practice clock grants 0.1 per 250 ms, up to 60.
type audience struct {
	invitation, board string
	version           uint32
	players           map[string]*wallet
}

type wallet struct {
	ticks, remaining int
	counts           lab.Counts
}

func (w *wallet) balance(ticks int) int {
	return min(lab.Bank*10, w.remaining+(ticks-w.ticks))
}

type PlayerView struct {
	Board             string
	Version           uint32
	Phase             string
	Ticks, Balance    int
	You               lab.Counts
	Paused, Contained bool
	Remaining, Hold   int
	Spore             uint32
	SporeIn, Counter  int
	Response          organism.Response
	Tissue            organism.View
}

type Shot struct {
	Invitation, Board string
	Tile              uint32
	Born, Number      int
}

func (r *Room) changed() {
	if r.audience != nil {
		r.audience.version++
	}
}

func (r *Room) admit(invitation, account string) (*wallet, error) {
	a := r.audience
	switch {
	case account == "":
		return nil, ErrSession
	case a == nil || invitation == "" || invitation != a.invitation:
		return nil, ErrClosed
	case r.match == nil:
		return &wallet{}, nil
	}
	if w := a.players[account]; w != nil {
		return w, nil
	}
	if len(a.players) >= maxPlayers {
		return nil, ErrFull
	}
	w := &wallet{ticks: r.match.Ticks, remaining: lab.Bank * 10}
	a.players[account] = w
	r.state.Joined = len(a.players)
	return w, nil
}

func (r *Room) Front(invitation, account string, seen uint32) (PlayerView, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, err := r.admit(invitation, account)
	if err != nil {
		return PlayerView{}, err
	}
	return r.view(w, seen), nil
}

func (r *Room) view(w *wallet, seen uint32) PlayerView {
	s, a := &r.state, r.audience
	out := PlayerView{
		Board: a.board, Version: a.version, Phase: s.Phase, Ticks: int(s.Elapsed / lab.Tick),
		Paused: s.Rules.Paused, Contained: s.Rules.Contain, Remaining: s.Rules.Remaining,
		Hold: s.Rules.Hold, Response: s.Rules.Response,
		Spore: s.Rules.Spore, SporeIn: s.Rules.SporeIn, Counter: s.Rules.Counter,
	}
	if r.match != nil {
		out.Balance = w.balance(out.Ticks)
		out.You = w.counts
		if seen != a.version {
			out.Tissue = r.match.Void.View()
		}
	}
	return out
}

// Compare-and-spend handles duplicate requests, stale growth and two tabs
// on one account under the same lock as a beat and an operator's pause.
func (r *Room) Strike(account string, shot Shot) (PlayerView, organism.Impact, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, err := r.admit(shot.Invitation, account)
	if err != nil {
		return PlayerView{}, organism.Impact{}, err
	}
	m := r.match
	if m == nil || shot.Board != r.audience.board || shot.Number != w.counts.Strikes+1 || w.balance(m.Ticks) < 10 {
		return r.view(w, 0), organism.Impact{}, nil
	}
	c := m.Void.Cells[shot.Tile]
	if c == nil || c.Born != shot.Born {
		return r.view(w, 0), organism.Impact{}, nil
	}
	hit, ok := m.Attack(shot.Tile)
	if !ok {
		return r.view(w, 0), organism.Impact{}, nil
	}
	w.remaining, w.ticks = w.balance(m.Ticks)-10, m.Ticks
	w.counts.Clicks++
	w.counts.Strikes++
	if hit.Freed {
		w.counts.Saved++
	}
	if hit.Killed {
		w.counts.Kills++
	}
	r.state.HumanStrikes++
	r.changed()
	prior := r.state.Rules.Response
	r.refresh()
	r.recordResponse(prior)
	impact := organism.Impact{Hit: true, Liberated: hit.Freed, Killed: hit.Killed}
	if !m.Active() {
		r.finish("defeated")
		final := r.view(w, 0)
		final.You, final.Balance = w.counts, w.remaining
		return final, impact, nil
	}
	return r.view(w, 0), impact, nil
}
