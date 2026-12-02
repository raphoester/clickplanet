//go:build testing

package stats

import (
	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// SeededRules is the set the migration keeps as default.
func SeededRules() cprules.Snapshot[*progressionv1.Rules] {
	return RulesNamed(cprules.Default, 2)
}

func RulesNamed(name cprules.SetName, freezesHeld uint32) cprules.Snapshot[*progressionv1.Rules] {
	return cprules.Snapshot[*progressionv1.Rules]{
		Name:  name,
		Rules: &progressionv1.Rules{Streak: &progressionv1.StreakRules{FreezesHeld: proto.Uint32(freezesHeld)}},
	}
}
