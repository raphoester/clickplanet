//go:build testing

package rules

import (
	"google.golang.org/protobuf/proto"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// Seeded is the set the migration keeps as default: missions on, five finished in a day, three open.
func Seeded() cprules.Snapshot[*missionsv1.Rules] {
	return cprules.Snapshot[*missionsv1.Rules]{
		Name:  cprules.Default,
		Rules: &missionsv1.Rules{Off: proto.Bool(false), MaxDonePerDay: proto.Uint32(5), Open: proto.Uint32(3)},
	}
}

// Named is default's values under another name, changed: a set that holds every value.
func Named(name cprules.SetName, change func(*missionsv1.Rules)) cprules.Snapshot[*missionsv1.Rules] {
	kept := Seeded()
	kept.Name = name
	change(kept.Rules)
	return kept
}

func AsIs(*missionsv1.Rules) {}
