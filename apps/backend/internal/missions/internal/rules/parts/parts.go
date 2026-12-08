package parts

import (
	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/missions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cprules"
)

// All is the one list of the missions' parts: a concept that reads the rules adds its Part here.
func All() cprules.Parts[*missionsv1.Rules] {
	return cprules.Parts[*missionsv1.Rules]{missions.Part}
}
