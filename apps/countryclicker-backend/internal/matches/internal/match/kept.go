package match

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var ErrNotRestorable = errors.New("the kept match does not restore")

// Kept is a match as the store keeps it. Its clocks are the time they had left, so the time the server is down is not
// played.
type Kept struct {
	ID ID
	// The room's id: its first match's.
	Room    ID
	Board   string
	Rules   rules.Rules
	Phase   Phase
	Left    time.Duration
	Version uint64
	Nations []Nation
	Players []KeptPlayer
	Bots    []KeptBot
	Holds   []Hold
}

type KeptPlayer struct {
	Seat   int
	Name   string
	Nation int
	Guest  string
	Takes  int
	// What the click cap still allows at once.
	Clicks float64
}

type KeptBot struct {
	Seat   int
	Name   string
	Nation int
	Takes  int
	// Until its next click.
	Wait time.Duration
}

// Hold is a tile a seat's take holds.
type Hold struct {
	Tile ground.Tile
	Seat int
}

// Kept is the match as it is at now. An ended match is kept for its result: it has no clock left.
func (m *Match) Kept(now time.Time) Kept {
	kept := Kept{
		ID:      m.id,
		Room:    m.room,
		Board:   m.ground.Name(),
		Rules:   m.rules,
		Phase:   m.phase,
		Left:    max(0, m.clock().Sub(now)),
		Version: m.version,
		Nations: append([]Nation{}, m.nations...),
	}
	for _, seat := range m.seats {
		if seat.bot != nil {
			kept.Bots = append(kept.Bots, KeptBot{
				Seat: seat.Index, Name: seat.Name, Nation: seat.Nation, Takes: seat.takes, Wait: max(0, seat.bot.next.Sub(now)),
			})
			continue
		}
		kept.Players = append(kept.Players, KeptPlayer{
			Seat: seat.Index, Name: seat.Name, Nation: seat.Nation, Guest: seat.Guest, Takes: seat.takes,
			Clicks: seat.cap.allowed(now),
		})
	}
	for i, holder := range m.holders {
		if holder != 0 {
			kept.Holds = append(kept.Holds, Hold{Tile: ground.Tile(i + 1), Seat: int(holder) - 1})
		}
	}
	return kept
}

func (m *Match) clock() time.Time {
	if m.phase == Countdown {
		return m.countdownEnds
	}
	return m.endsAt
}

// Restore is the kept match on g, its clock running again from now.
func (k Kept) Restore(g *ground.Ground, now time.Time) (*Match, error) {
	if k.Board != g.Name() {
		return nil, fmt.Errorf("%w: it plays the board %q, the server %q", ErrNotRestorable, k.Board, g.Name())
	}
	if err := k.Rules.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotRestorable, err)
	}
	interval, err := k.Rules.Bots.Interval()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotRestorable, err)
	}
	m := &Match{
		id:      k.ID,
		room:    k.Room,
		ground:  g,
		rules:   k.Rules,
		phase:   k.Phase,
		botPace: interval,
		version: k.Version,
		owners:  make([]Owner, g.Tiles()),
		holders: make([]uint8, g.Tiles()),
	}
	switch k.Phase {
	case Countdown:
		m.countdownEnds = now.Add(k.Left)
		m.endsAt = m.countdownEnds.Add(k.Rules.Length)
	case Playing:
		m.countdownEnds = now
		m.endsAt = now.Add(k.Left)
	case Ended:
		m.countdownEnds, m.endsAt = now, now
	default:
		return nil, fmt.Errorf("%w: phase %d", ErrNotRestorable, k.Phase)
	}
	if err := m.restoreNations(k.Nations); err != nil {
		return nil, err
	}
	if err := m.restoreSeats(k, now); err != nil {
		return nil, err
	}
	for _, hold := range k.Holds {
		if !g.Valid(hold.Tile) || hold.Seat < 0 || hold.Seat >= len(m.seats) {
			return nil, fmt.Errorf("%w: seat %d holds tile %d", ErrNotRestorable, hold.Seat, hold.Tile)
		}
		m.owners[hold.Tile-1] = m.nations[m.seats[hold.Seat].Nation].Owner()
		m.holders[hold.Tile-1] = uint8(hold.Seat + 1) //nolint:gosec // a match has a handful of seats.
	}
	return m, nil
}

func (m *Match) restoreNations(nations []Nation) error {
	want := m.rules.Nations()
	if len(nations) != want && (m.phase != Countdown || len(nations) < 1 || len(nations) > want) {
		return fmt.Errorf("%w: %d nations in a match of %d", ErrNotRestorable, len(nations), want)
	}
	for i, nation := range nations {
		capital, ok := m.ground.Capital(nation.Flag)
		if nation.Index != i || !ok || capital != nation.Capital {
			return fmt.Errorf("%w: nation %d, %s, at %d", ErrNotRestorable, nation.Index, nation.Flag, nation.Capital)
		}
		m.nations = append(m.nations, nation)
		if m.phase != Countdown {
			m.owners[nation.Capital-1] = nation.Owner()
		}
	}
	return nil
}

func (m *Match) restoreSeats(k Kept, now time.Time) error {
	if m.phase == Countdown && len(k.Bots) > 0 {
		return fmt.Errorf("%w: bots in a room still counting down", ErrNotRestorable)
	}
	seats := make([]*Seat, len(k.Players)+len(k.Bots))
	place := func(seat Seat) error {
		if seat.Index < 0 || seat.Index >= len(seats) || seats[seat.Index] != nil || seat.Nation < 0 ||
			seat.Nation >= len(m.nations) {
			return fmt.Errorf("%w: seat %d of nation %d", ErrNotRestorable, seat.Index, seat.Nation)
		}
		seats[seat.Index] = &seat
		return nil
	}
	for _, player := range k.Players {
		c := newBucket(m.rules, now)
		c.tokens = math.Min(c.burst, player.Clicks)
		if err := place(Seat{
			Index: player.Seat, Name: player.Name, Nation: player.Nation, Guest: player.Guest, cap: c, takes: player.Takes,
		}); err != nil {
			return err
		}
	}
	for _, b := range k.Bots {
		if err := place(Seat{
			Index: b.Seat, Name: b.Name, Nation: b.Nation, takes: b.Takes,
			bot: &bot{interval: m.botPace, next: now.Add(b.Wait)},
		}); err != nil {
			return err
		}
	}
	for _, seat := range seats {
		m.seats = append(m.seats, *seat)
	}
	for nation := range m.nations {
		seated := m.seated(nation)
		if seated > m.rules.SeatsPerNation || (m.phase == Countdown && seated == 0) {
			return fmt.Errorf("%w: %d seats in nation %d", ErrNotRestorable, seated, nation)
		}
	}
	return nil
}
