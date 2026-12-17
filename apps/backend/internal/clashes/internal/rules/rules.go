package rules

import (
	"time"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clashesv1controller/clashmessage"
)

func RulesOf(snapshot *clashesv1.Rules) (clash.Rules, error) {
	return clash.RulesOf(clash.RulesSnapshot{ //nolint:wrapcheck // it names every number that cannot play.
		OrganiserLevel: snapshot.GetOrganiserLevel(), RegionSharePercent: snapshot.GetRegionSharePercent(),
		LeastRegionTiles: snapshot.GetLeastRegionTiles(), MostBet: snapshot.GetMostBet(),
		MostTeamSize: snapshot.GetMostTeamSize(), MostCountries: snapshot.GetMostCountries(),
		FreeOrganised: snapshot.GetFreeOrganised(), FreeJoined: snapshot.GetFreeJoined(),
		StartDelay: time.Duration(snapshot.GetStartDelayMs()) * time.Millisecond,
		Games:      clashmessage.GamesOf(snapshot.GetGames()),
	})
}

func Snapshot(kept clash.Rules) *clashesv1.Rules {
	s := kept.Snapshot()
	return &clashesv1.Rules{
		OrganiserLevel: s.OrganiserLevel, RegionSharePercent: s.RegionSharePercent, LeastRegionTiles: s.LeastRegionTiles,
		MostBet: s.MostBet, MostTeamSize: s.MostTeamSize, MostCountries: s.MostCountries, FreeOrganised: s.FreeOrganised,
		FreeJoined: s.FreeJoined, StartDelayMs: uint32(s.StartDelay.Milliseconds()), //nolint:gosec // at most a minute.
		Games: clashmessage.Games(s.Games),
	}
}
