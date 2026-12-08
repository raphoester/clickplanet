package stats

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// FreezeRules is what the streak plays (progression.v1.StreakRules).
type FreezeRules struct {
	Held uint32
}

const mostFreezesHeld = 30

var ErrTooManyFreezesHeld = fmt.Errorf("freezesHeld is above %d", mostFreezesHeld)

func (r FreezeRules) Validate() error {
	if r.Held > mostFreezesHeld {
		return ErrTooManyFreezesHeld
	}
	return nil
}

func FreezeRulesOf(rules *progressionv1.Rules) FreezeRules {
	return FreezeRules{Held: rules.GetStreak().GetFreezesHeld()}
}

var Part = cprules.PartOf[*progressionv1.Rules, FreezeRules]{Key: "streak", Read: FreezeRulesOf}

// FreezeSource is who gives an account freezes: the operator and the coins' shop now, the euros later.
type FreezeSource string

const (
	FromOperator FreezeSource = "operator"
	FromCoins    FreezeSource = "coins"
)

// FreezeGrantID is a grant's id, its source's first, so no two sources' ids meet.
type FreezeGrantID string

const longestGrantID = 64

var ErrBadGrantID = fmt.Errorf("a grant id is 1 to %d characters", longestGrantID)

func FreezeGrantIDOf(source FreezeSource, id string) (FreezeGrantID, error) {
	if id == "" || utf8.RuneCountInString(id) > longestGrantID {
		return "", ErrBadGrantID
	}
	return FreezeGrantID(string(source) + ":" + id), nil
}

type FreezeGrant struct {
	ID      FreezeGrantID
	Freezes uint32
}

var (
	ErrNoFreezes      = errors.New("a grant gives at least one freeze")
	ErrGrantedAlready = errors.New("the grant gave its freezes already")
	ErrFreezesFull    = errors.New("the account would hold more freezes than the rules let it")
)

// WithFreezesGranted refuses the whole grant past the rules' freezes held, so a sale never pays for a freeze not kept.
func (s Stats) WithFreezesGranted(grant FreezeGrant, rules FreezeRules) (Stats, error) {
	switch {
	case grant.Freezes == 0:
		return s, ErrNoFreezes
	case s.Granted(grant.ID):
		return s, ErrGrantedAlready
	case uint64(s.freezes)+uint64(grant.Freezes) > uint64(rules.Held):
		return s, fmt.Errorf("%w: it holds %d of %d", ErrFreezesFull, s.freezes, rules.Held)
	}
	s.freezes += grant.Freezes
	s.freezeGrants = append(slices.Clone(s.freezeGrants), grant.ID)
	return s, nil
}

// FreezesGranted leaves the stats as they are when the rule refuses the grant under the lock: the caller asked it before.
func FreezesGranted(grant FreezeGrant, rules FreezeRules) func(Stats) Stats {
	return func(s Stats) Stats {
		granted, err := s.WithFreezesGranted(grant, rules)
		if err != nil {
			return s
		}
		return granted
	}
}

func (s Stats) Granted(id FreezeGrantID) bool { return slices.Contains(s.freezeGrants, id) }

func (s Stats) FreezesHeld() uint32 { return s.freezes }

// FrozenDays is every day a freeze kept on a streak, in order: none of them is a day played.
func (s Stats) FrozenDays() []Day { return daysOf(s.frozenDays) }

// Today is the streak as of a UTC day: progressionread's StreakNow, FreezesNow and FrozenNow are the same rule in SQL.
type Today struct {
	Streak      uint32
	FreezesHeld uint32
	FrozenDays  []Day
}

// AsOf keeps the streak through the days missed while the freezes held cover them all; past them it reads 0 and uses none.
func (s Stats) AsOf(day Day) Today {
	missed, kept := s.missedBefore(day)
	if !kept {
		return Today{FreezesHeld: s.freezes}
	}
	var frozen []Day
	for _, frozenDay := range s.frozenDays {
		if s.streak.Covers(frozenDay) {
			frozen = append(frozen, frozenDay)
		}
	}
	return Today{
		Streak:      s.streak.days + uint32(len(missed)), //nolint:gosec // at most the freezes held.
		FreezesHeld: s.freezes - uint32(len(missed)),     //nolint:gosec // as above.
		FrozenDays:  daysOf(append(frozen, missed...)),
	}
}

func (s Stats) missedBefore(day Day) ([]Day, bool) {
	last := s.streak.lastDay
	if last.Empty() || day.Before(last) {
		return nil, false
	}
	var missed []Day
	for missedDay := last.Following(); missedDay.Before(day); missedDay = missedDay.Following() {
		if uint32(len(missed)) == s.freezes { //nolint:gosec // at most the freezes held.
			return nil, false
		}
		missed = append(missed, missedDay)
	}
	return missed, true
}
