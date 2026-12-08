package arenas

import (
	"errors"
	"fmt"
	"time"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

const maxFreeze = 30 * time.Second

// EndsWhen is when an arena's game is over: at the battle's end, or once the last flag stands.
type EndsWhen int

const (
	EndsAtTime EndsWhen = iota + 1
	EndsWhenLastFlagStanding
)

// Rules is a rule set's arena. On, a battle that plays the set is an arena battle, fought on a fresh map: the gamemaster
// reads it, and asks planet to open and close the arena. Freeze is how long an arena takes no play after its map plays
// and before the battle ends. Board is the board the fresh map plays: empty, the world's. EndsWhen is when its game is
// over before the battle's end; KnockOut, the set's capitals.knockOut, which the last flag standing needs.
type Rules struct {
	On       bool
	Freeze   time.Duration
	Board    clicks.BoardName
	EndsWhen EndsWhen
	KnockOut bool
}

// Over is true once the arena's game is finished under the rules: with the last flag standing, one flag or none still
// stands after a knock-out. A map that opens with one capital or none never had one.
func (r Rules) Over(standing clicks.Standing) bool {
	return r.EndsWhen == EndsWhenLastFlagStanding && standing.Out > 0 && standing.Flags <= 1
}

func (r Rules) Validate() error {
	if r.Freeze < 0 || r.Freeze > maxFreeze {
		return fmt.Errorf("freeze is %s, outside 0s to %s", r.Freeze, maxFreeze)
	}
	switch r.EndsWhen {
	case EndsAtTime:
	case EndsWhenLastFlagStanding:
		if !r.On || !r.KnockOut {
			return errors.New("endsWhen is lastFlagStanding, which needs arena.on and capitals.knockOut")
		}
	default:
		return errors.New("endsWhen is unset: time or lastFlagStanding")
	}
	if r.Board != "" {
		if _, err := cpboards.Named(cpboards.Files(), string(r.Board)); err != nil {
			return fmt.Errorf("board: %w", err)
		}
	}
	return nil
}

var Part = cprules.PartOf[*planetv1.Rules, Rules]{
	Key: "arena",
	Read: func(m *planetv1.Rules) Rules {
		return Rules{
			On: m.GetArena().GetOn(), Freeze: m.GetArena().GetFreeze().AsDuration(),
			Board: clicks.BoardName(m.GetArena().GetBoard()), EndsWhen: endsWhenOf(m.GetArena().GetEndsWhen()),
			KnockOut: m.GetCapitals().GetKnockOut(),
		}
	},
	InDefault: func(r Rules) error {
		if r.On {
			return errors.New("on: default never plays in an arena, or every battle would")
		}
		if r.Board != "" {
			return errors.New("board: default names none, so an arena plays the world's board unless its set names one")
		}
		return nil
	},
}

func endsWhenOf(end planetv1.ArenaEnd) EndsWhen {
	switch end {
	case planetv1.ArenaEnd_ARENA_END_TIME:
		return EndsAtTime
	case planetv1.ArenaEnd_ARENA_END_LAST_FLAG_STANDING:
		return EndsWhenLastFlagStanding
	case planetv1.ArenaEnd_ARENA_END_UNSPECIFIED:
		return 0
	}
	return 0
}
