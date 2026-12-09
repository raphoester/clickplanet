package match

import (
	"cmp"
	"slices"
	"time"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

// Snapshot is the whole match, copied: a stream sends it as it opens, and again when the phase changes.
type Snapshot struct {
	ID ID
	// The room's id, which the page knows the match by.
	Room          ID
	Board         string
	Phase         Phase
	CountdownEnds time.Time
	EndsAt        time.Time
	Nations       []NationCount
	Seats         []SeatView
	Settings      rules.Settings
	// The owner holds the countdown.
	Stopped bool
	Owners  []Owner
	// Every tile with shields on it, with its count.
	Shields []Strike
	// Every tile with a box on it, and every tile a live virus infects.
	Boxes    []ground.Tile
	Infected []ground.Tile
	// The arc the page draws a blast's aim in, in radians.
	BombRadius float64
	Loot       rules.Loot
	// What a click on a tile of another nation spends.
	EnemyCost float64
	Version   uint64
}

type NationCount struct {
	Nation
	Tiles int
	// Wiped out or knocked out: it holds no tile, and plays no more.
	Out bool
}

type SeatView struct {
	Index  int
	Name   string
	Nation int
	Bot    bool
	Guest  string
	// The charges it holds.
	Charges Charges
	// The clicks it holds, read at the match's last move: none while the match does not play.
	Clicks cpratelimit.State
}

func (m *Match) ID() ID {
	return m.id
}

// Room is the room's id: its first match's.
func (m *Match) Room() ID {
	return m.room
}

// IsRematch is whether the match is a room's next one, after its first.
func (m *Match) IsRematch() bool {
	return m.id != m.room
}

func (m *Match) Phase() Phase {
	return m.phase
}

func (m *Match) Rules() rules.Rules {
	return m.rules
}

func (m *Match) Snapshot() Snapshot {
	seats := make([]SeatView, len(m.seats))
	for i, seat := range m.seats {
		seats[i] = SeatView{
			Index: seat.Index, Name: seat.Name, Nation: seat.Nation, Bot: seat.Bot(), Guest: seat.Guest,
			Charges: seat.charges, Clicks: m.stock(i),
		}
	}
	var shields []Strike
	for i, count := range m.shields {
		if count > 0 {
			shields = append(shields, Strike{Tile: ground.Tile(i + 1), Shields: int(count)})
		}
	}
	var boxes []ground.Tile
	for i, box := range m.boxes {
		if box {
			boxes = append(boxes, ground.Tile(i+1))
		}
	}
	return Snapshot{
		ID:            m.id,
		Room:          m.room,
		Board:         m.ground.Name(),
		Phase:         m.phase,
		CountdownEnds: m.countdownEnds,
		EndsAt:        m.endsAt,
		Nations:       m.counts(),
		Seats:         seats,
		Settings:      m.rules.Settings(),
		Stopped:       m.Stopped(),
		Owners:        slices.Clone(m.owners),
		Shields:       shields,
		Boxes:         boxes,
		Infected:      m.Infected(),
		BombRadius:    m.BombRadius(),
		Loot:          m.rules.Loot,
		EnemyCost:     m.rules.EnemyClickCost,
		Version:       m.version,
	}
}

// Summary is the room as the public list shows it: its phase, its countdown, and the guests of each nation. Its ID is
// the room's.
type Summary struct {
	ID            ID
	Phase         Phase
	CountdownEnds time.Time
	Stopped       bool
	Settings      rules.Settings
	Nations       []NationGuests
	Humans        int
}

type NationGuests struct {
	Flag   ground.Flag
	Humans int
}

func (m *Match) Summary() Summary {
	nations := make([]NationGuests, len(m.nations))
	for i, nation := range m.nations {
		nations[i].Flag = nation.Flag
	}
	for _, seat := range m.seats {
		if !seat.Bot() {
			nations[seat.Nation].Humans++
		}
	}
	return Summary{
		ID:            m.room,
		Phase:         m.phase,
		CountdownEnds: m.countdownEnds,
		Stopped:       m.Stopped(),
		Settings:      m.rules.Settings(),
		Nations:       nations,
		Humans:        m.Humans(),
	}
}

func (m *Match) counts() []NationCount {
	counts := make([]NationCount, len(m.nations))
	for i, nation := range m.nations {
		counts[i] = NationCount{Nation: nation, Out: m.Out(i)}
	}
	for _, owner := range m.owners {
		if owner != 0 {
			counts[owner-1].Tiles++
		}
	}
	return counts
}

// Result is how the match ended: the nation with the most tiles wins, a tie to the lower index; when one nation stood
// alone, it is that one. Every seat is ranked by the tiles it took, in its nation and in the match: a tie to the lower
// seat.
type Result struct {
	Reason  EndReason
	Winner  int
	Ranking []NationCount
	// Most tiles taken first.
	Seats []SeatResult
}

type SeatResult struct {
	SeatView
	// The takes the seat made.
	Taken int
	// 1 for the most taken in its nation.
	NationRank int
	// 1 for the most taken in the match, bots counted.
	MatchRank int
}

func (m *Match) Result() Result {
	ranking := m.counts()
	slices.SortStableFunc(ranking, func(a, b NationCount) int { return cmp.Compare(b.Tiles, a.Tiles) })
	views := m.Snapshot().Seats
	seats := make([]SeatResult, len(m.seats))
	for i, seat := range m.seats {
		seats[i] = SeatResult{SeatView: views[i], Taken: seat.takes}
	}
	slices.SortStableFunc(seats, func(a, b SeatResult) int { return cmp.Compare(b.Taken, a.Taken) })
	inNation := map[int]int{}
	for i := range seats {
		inNation[seats[i].Nation]++
		seats[i].MatchRank, seats[i].NationRank = i+1, inNation[seats[i].Nation]
	}
	return Result{Reason: m.reason, Winner: ranking[0].Index, Ranking: ranking, Seats: seats}
}
