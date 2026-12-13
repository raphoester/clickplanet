package rules

import (
	"time"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
)

// The snapshot is the wire's message: postgres keeps it as protojson, and the operator's calls carry it.
func RulesOf(snapshot *lobbiesv1.Rules) (lobby.Rules, error) {
	return lobby.RulesOf(lobby.RulesSnapshot{ //nolint:wrapcheck // it names every number that cannot play.
		OrganiserLevel: snapshot.GetOrganiserLevel(), RegionSharePercent: snapshot.GetRegionSharePercent(),
		LeastRegionTiles: snapshot.GetLeastRegionTiles(), MostBet: snapshot.GetMostBet(),
		MostTeamSize: snapshot.GetMostTeamSize(), MostCountries: snapshot.GetMostCountries(),
		FreeOrganised: snapshot.GetFreeOrganised(), FreeJoined: snapshot.GetFreeJoined(),
		StartDelay: time.Duration(snapshot.GetStartDelayMs()) * time.Millisecond,
	})
}

func Snapshot(kept lobby.Rules) *lobbiesv1.Rules {
	s := kept.Snapshot()
	return &lobbiesv1.Rules{
		OrganiserLevel: s.OrganiserLevel, RegionSharePercent: s.RegionSharePercent, LeastRegionTiles: s.LeastRegionTiles,
		MostBet: s.MostBet, MostTeamSize: s.MostTeamSize, MostCountries: s.MostCountries, FreeOrganised: s.FreeOrganised,
		FreeJoined: s.FreeJoined, StartDelayMs: uint32(s.StartDelay.Milliseconds()), //nolint:gosec // at most a minute.
	}
}
