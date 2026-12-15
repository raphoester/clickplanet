package books

import (
	"errors"
	"fmt"
	"time"
)

type Country string

// RoundID is the id another module gave a round: scoring only repeats it.
type RoundID string

func ParseRoundID(id string) (RoundID, error) {
	if err := checkID(id); err != nil {
		return "", fmt.Errorf("round %q: %w", id, err)
	}
	return RoundID(id), nil
}

const MaxTimes = 10

var ErrInvalidTimes = fmt.Errorf("a round scores 1 to %d times its points", MaxTimes)

// ErrRefused is a call that can never apply: made again, it is refused again.
var ErrRefused = errors.New("refused")

// Round credits its book once scored: the countries placed by its ranking, times Times.
type Round struct {
	ID       RoundID
	Book     BookID
	Times    uint32
	Ranking  Ranking
	StartsAt time.Time
	Scored   bool
	// EndsAt is a scored round's.
	EndsAt time.Time
}

func NewRound(id RoundID, book BookID, times uint32, ranking Ranking, startsAt time.Time) (Round, error) {
	if err := checkTimes(times); err != nil {
		return Round{}, fmt.Errorf("round %q: %w", id, err)
	}
	return Round{ID: id, Book: book, Times: times, Ranking: ranking, StartsAt: startsAt.UTC()}, nil
}

func checkTimes(times uint32) error {
	if times < 1 || times > MaxTimes {
		return fmt.Errorf("%w, not %d", ErrInvalidTimes, times)
	}
	return nil
}

// Holds says whether a take at a time counts in the round's numbers: from its start, and before its end once scored.
func (r Round) Holds(at time.Time) bool {
	return !at.Before(r.StartsAt) && (!r.Scored || at.Before(r.EndsAt))
}

func (r Round) Ending() Ending {
	return Ending{At: r.EndsAt}
}

// TransfersSince asks for the transfers that would otherwise count as ground gained.
// A zero time leaves them out of the map read.
func (r Round) TransfersSince() time.Time {
	if _, ok := r.Ranking.(HeldAndGainRanking); ok {
		return r.StartsAt
	}
	return time.Time{}
}

// ScoredAt is the round scored at its end from the map then, against the map it opened on.
func (r Round) ScoredAt(endsAt time.Time, start Start, end Snapshot) Scored {
	r.Scored, r.EndsAt = true, endsAt.UTC()
	return Scored{Round: r, Results: r.Results(start, end)}
}

// Snapshot is the map at a round's end: the tiles each country holds, the tiles each took during the round (Fights),
// and when each flag knocked out of the map went out (Out).
type Snapshot struct {
	Tiles  uint32
	Held   map[Country]uint32
	Fights map[Country]uint32
	Out    map[Country]time.Time
	// NetTransfers is the tiles each country received less those it gave away since the round opened.
	NetTransfers map[Country]int64
}

// Start is the tiles each country held when a round opened; an empty one counts from nothing.
type Start map[Country]uint32

// CountsFromNothing is a round told to, or the first of its book: the map it opens on goes blank just after (a battle
// played on a blank map, a season's reset).
func CountsFromNothing(told bool, before []Round) bool {
	return told || len(before) == 0
}
