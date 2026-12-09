package match

import (
	"errors"
	"fmt"
	"slices"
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
	Room ID
	// The board names the rules' map size: Rules.Size is left empty.
	Board string
	Rules rules.Rules
	Phase Phase
	// The owner holds the countdown.
	Stopped bool
	// Why an ended match ended: none for one still to end.
	Reason  EndReason
	Left    time.Duration
	Version uint64
	Nations []Nation
	Players []KeptPlayer
	Bots    []KeptBot
	Holds   []Hold
	// The tiles a take held once, and a bomb blanked: a capital among them is neutral now.
	Cleared []ground.Tile
	// Every tile with shields on it, a capital's or placed, and how many.
	Shields []Strike
	// The tiles with a box on them.
	Boxes []ground.Tile
	// The live viruses, oldest first.
	Viruses []KeptVirus
}

// KeptVirus is a live virus: the time to its next spread is kept, so it pauses with the match's clock.
type KeptVirus struct {
	Seat       int
	Tiles      []ground.Tile
	Infections int
	Wait       time.Duration
}

type KeptPlayer struct {
	Seat   int
	Name   string
	Nation int
	Guest  string
	Takes  int
	// The clicks it holds.
	Clicks  float64
	Charges Charges
}

type KeptBot struct {
	Seat   int
	Name   string
	Nation int
	Takes  int
	// Until its next click.
	Wait time.Duration
	// The clicks it holds.
	Clicks  float64
	Charges Charges
}

// Hold is a tile a seat's take holds.
type Hold struct {
	Tile ground.Tile
	Seat int
}

// Kept is the match as it is at now. An ended match is kept for its result: it has no clock left.
func (m *Match) Kept(now time.Time) Kept {
	if m.watch != nil && now.After(m.watch.at) {
		m.watch.at = now
	}
	kept := Kept{
		ID:      m.id,
		Room:    m.room,
		Board:   m.ground.Name(),
		Rules:   m.rules.OnSize(""),
		Phase:   m.phase,
		Stopped: m.Stopped(),
		Reason:  m.reason,
		Left:    max(0, m.clock().Sub(now)),
		Version: m.version,
	}
	kept.Nations = slices.Clone(m.nations)
	for _, nation := range m.nations {
		if m.phase != Countdown && m.owners[nation.Capital-1] == 0 {
			kept.Cleared = append(kept.Cleared, nation.Capital)
		}
	}
	for _, seat := range m.seats {
		if seat.bot != nil {
			kept.Bots = append(kept.Bots, KeptBot{
				Seat: seat.Index, Name: seat.Name, Nation: seat.Nation, Takes: seat.takes, Wait: max(0, seat.bot.next.Sub(now)),
				Clicks: m.stock(seat.Index).Tokens, Charges: seat.charges,
			})
			continue
		}
		kept.Players = append(kept.Players, KeptPlayer{
			Seat: seat.Index, Name: seat.Name, Nation: seat.Nation, Guest: seat.Guest, Takes: seat.takes,
			Clicks: m.stock(seat.Index).Tokens, Charges: seat.charges,
		})
	}
	for i, holder := range m.holders {
		if holder != 0 {
			kept.Holds = append(kept.Holds, Hold{Tile: ground.Tile(i + 1), Seat: int(holder) - 1})
		}
		if m.shields[i] > 0 {
			kept.Shields = append(kept.Shields, Strike{Tile: ground.Tile(i + 1), Shields: int(m.shields[i])})
		}
		if m.boxes[i] {
			kept.Boxes = append(kept.Boxes, ground.Tile(i+1))
		}
	}
	for _, v := range m.viruses {
		kept.Viruses = append(kept.Viruses, KeptVirus{
			Seat: v.seat, Tiles: slices.Clone(v.tiles), Infections: v.infections, Wait: max(0, v.next.Sub(now)),
		})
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
	size, err := rules.SizeOf(k.Board)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotRestorable, err)
	}
	k.Rules.Size = size
	if err := k.Rules.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotRestorable, err)
	}
	play, err := botPlayOf(k.Rules.Bots)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotRestorable, err)
	}
	m := &Match{
		id:        k.ID,
		room:      k.Room,
		ground:    g,
		rules:     k.Rules,
		phase:     k.Phase,
		stopped:   k.Stopped,
		reason:    k.Reason,
		botPlay:   play,
		version:   k.Version,
		owners:    make([]Owner, g.Tiles()),
		holders:   make([]uint8, g.Tiles()),
		shields:   make([]uint8, g.Tiles()),
		boxes:     make([]bool, g.Tiles()),
		infection: map[ground.Tile]*virus{},
	}
	switch k.Phase {
	case Countdown:
		m.countdownEnds = now.Add(k.Left)
		m.endsAt = m.countdownEnds.Add(k.Rules.Length)
	case Playing:
		m.countdownEnds = now
		m.endsAt = now.Add(k.Left)
		m.drops = m.dropsAt(k.Left)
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
	for _, tile := range k.Cleared {
		if !g.Valid(tile) {
			return nil, fmt.Errorf("%w: tile %d cleared, off the board", ErrNotRestorable, tile)
		}
		m.owners[tile-1], m.holders[tile-1] = 0, 0
	}
	if err := m.restoreShields(k.Shields); err != nil {
		return nil, err
	}
	if err := m.restoreLoot(k, now); err != nil {
		return nil, err
	}
	return m, nil
}

// restoreLoot puts back the boxes, and each live virus on the tiles of its nation it still infects, its next spread
// as far off as it was.
func (m *Match) restoreLoot(k Kept, now time.Time) error {
	for _, tile := range k.Boxes {
		if !m.ground.Valid(tile) {
			return fmt.Errorf("%w: a box on tile %d, off the board", ErrNotRestorable, tile)
		}
		m.boxes[tile-1] = true
	}
	for _, kept := range k.Viruses {
		if kept.Seat < 0 || kept.Seat >= len(m.seats) || kept.Infections < 1 {
			return fmt.Errorf("%w: a virus of seat %d", ErrNotRestorable, kept.Seat)
		}
		owner := m.nations[m.seats[kept.Seat].Nation].Owner()
		v := &virus{seat: kept.Seat, infections: kept.Infections, next: now.Add(kept.Wait)}
		for _, tile := range kept.Tiles {
			if !m.ground.Valid(tile) || m.owners[tile-1] != owner || m.infection[tile] != nil {
				return fmt.Errorf("%w: a virus of seat %d on tile %d", ErrNotRestorable, kept.Seat, tile)
			}
			v.tiles = append(v.tiles, tile)
			m.infection[tile] = v
		}
		m.viruses = append(m.viruses, v)
	}
	return nil
}

// restoreShields counts each nation's tiles, a nation that holds none is out, and puts back the shields on each tile a
// nation holds.
func (m *Match) restoreShields(shields []Strike) error {
	if m.phase == Countdown {
		return nil
	}
	m.tiles, m.out = make([]int, len(m.nations)), make([]bool, len(m.nations))
	for _, owner := range m.owners {
		if owner != 0 {
			m.tiles[owner-1]++
		}
	}
	for i := range m.nations {
		m.out[i] = m.tiles[i] == 0
	}
	for _, shielded := range shields {
		if !m.ground.Valid(shielded.Tile) || m.owners[shielded.Tile-1] == 0 || shielded.Shields < 1 ||
			shielded.Shields > rules.MaxShields {
			return fmt.Errorf("%w: %d shields on tile %d", ErrNotRestorable, shielded.Shields, shielded.Tile)
		}
		m.shields[shielded.Tile-1] = uint8(shielded.Shields)
	}
	return nil
}

func (m *Match) restoreNations(nations []Nation) error {
	want := m.rules.Nations()
	if len(nations) < 1 || len(nations) > want {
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
	clicks := make([]float64, len(seats))
	place := func(seat Seat) error {
		if seat.Index < 0 || seat.Index >= len(seats) || seats[seat.Index] != nil || seat.Nation < 0 ||
			seat.Nation >= len(m.nations) || !seat.charges.within(m.rules.Loot) {
			return fmt.Errorf("%w: seat %d of nation %d", ErrNotRestorable, seat.Index, seat.Nation)
		}
		seats[seat.Index] = &seat
		return nil
	}
	for _, player := range k.Players {
		if player.Seat >= 0 && player.Seat < len(clicks) {
			clicks[player.Seat] = player.Clicks
		}
	}
	for _, b := range k.Bots {
		if b.Seat >= 0 && b.Seat < len(clicks) {
			clicks[b.Seat] = b.Clicks
		}
	}
	for _, player := range k.Players {
		if err := place(Seat{
			Index: player.Seat, Name: player.Name, Nation: player.Nation, Guest: player.Guest, takes: player.Takes,
			charges: player.Charges,
		}); err != nil {
			return err
		}
	}
	for _, b := range k.Bots {
		if err := place(Seat{
			Index: b.Seat, Name: b.Name, Nation: b.Nation, takes: b.Takes, charges: b.Charges,
			bot: &bot{interval: m.botPlay.interval, next: now.Add(b.Wait), mind: m.botPlay.plan},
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
	if m.phase == Playing {
		m.bank(now, func(seat Seat, _ float64) float64 { return clicks[seat.Index] })
	}
	return nil
}
