package missions

import (
	"errors"
	"fmt"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// Rules say whether a player's missions run, how many an account finishes in Window, and how many it has open: the
// missions keep rule sets of their own (missions.rule_sets), which the gamemaster plays by name.
type Rules struct {
	Off           bool
	MaxDonePerDay int
	Open          int
}

func RulesOf(m *missionsv1.Rules) Rules {
	return Rules{Off: m.GetOff(), MaxDonePerDay: int(m.GetMaxDonePerDay()), Open: int(m.GetOpen())}
}

const (
	mostDonePerDay = 50
	mostOpen       = 9
)

func (r Rules) Validate() error {
	return errors.Join(between("maxDonePerDay", r.MaxDonePerDay, 1, mostDonePerDay), between("open", r.Open, 1, mostOpen))
}

func between(name string, value, least, most int) error {
	if value >= least && value <= most {
		return nil
	}
	return fmt.Errorf("%s is %d, and must be %d to %d", name, value, least, most)
}

// Part is the missions' rules in a set: every value of it, each named by its path in missions.v1.Rules.
var Part = cprules.PartOf[*missionsv1.Rules, Rules]{Key: "missions", Read: RulesOf, Root: true}
