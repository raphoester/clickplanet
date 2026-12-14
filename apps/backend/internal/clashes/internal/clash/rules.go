package clash

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidRules = errors.New("these rules cannot play")
	ErrLevel        = errors.New("the player's level is below the organisers' level")
	ErrDailyLimit   = errors.New("the day's free clashes are used")
)

const (
	maxBet = 1_000
	// The page draws a clash of four countries at most.
	maxCountries = 4
)

// The knobs of the clashes, one document the operator edits.
type Rules struct {
	organiserLevel     uint32
	regionSharePercent uint32
	leastRegionTiles   uint32
	mostBet            uint32
	mostTeamSize       uint32
	mostCountries      uint32
	freeOrganised      uint32
	freeJoined         uint32
	startDelay         time.Duration
}

type RulesSnapshot struct {
	OrganiserLevel     uint32
	RegionSharePercent uint32
	LeastRegionTiles   uint32
	MostBet            uint32
	MostTeamSize       uint32
	MostCountries      uint32
	FreeOrganised      uint32
	FreeJoined         uint32
	StartDelay         time.Duration
}

func RulesOf(s RulesSnapshot) (Rules, error) {
	switch {
	case s.RegionSharePercent > 99:
		return Rules{}, fmt.Errorf("%w: a region share is below 100 percent", ErrInvalidRules)
	case s.LeastRegionTiles == 0:
		return Rules{}, fmt.Errorf("%w: a region holds at least one tile", ErrInvalidRules)
	case s.MostBet == 0 || s.MostBet > maxBet:
		return Rules{}, fmt.Errorf("%w: the most bet is 1 to %d tiles", ErrInvalidRules, maxBet)
	case s.MostTeamSize == 0:
		return Rules{}, fmt.Errorf("%w: a team holds at least one player", ErrInvalidRules)
	case s.MostCountries < 2 || s.MostCountries > maxCountries:
		return Rules{}, fmt.Errorf("%w: a clash is 2 to %d countries", ErrInvalidRules, maxCountries)
	case s.StartDelay < 0 || s.StartDelay > time.Minute:
		return Rules{}, fmt.Errorf("%w: the start delay is 0 to 60 seconds", ErrInvalidRules)
	}
	return Rules{
		organiserLevel: s.OrganiserLevel, regionSharePercent: s.RegionSharePercent, leastRegionTiles: s.LeastRegionTiles,
		mostBet: s.MostBet, mostTeamSize: s.MostTeamSize, mostCountries: s.MostCountries,
		freeOrganised: s.FreeOrganised, freeJoined: s.FreeJoined, startDelay: s.StartDelay,
	}, nil
}

func (r Rules) Snapshot() RulesSnapshot {
	return RulesSnapshot{
		OrganiserLevel: r.organiserLevel, RegionSharePercent: r.regionSharePercent, LeastRegionTiles: r.leastRegionTiles,
		MostBet: r.mostBet, MostTeamSize: r.mostTeamSize, MostCountries: r.mostCountries,
		FreeOrganised: r.freeOrganised, FreeJoined: r.freeJoined, StartDelay: r.startDelay,
	}
}

func (r Rules) CheckOrganiser(level uint32) error {
	if level < r.organiserLevel {
		return fmt.Errorf("%w: level %d, %d needed", ErrLevel, level, r.organiserLevel)
	}
	return nil
}

// The clashes a player played in a game day, a cancelled one not counted.
type Allowance struct {
	Organised uint32
	Joined    uint32
}

func (r Rules) CheckOrganise(day Allowance) error {
	if day.Organised >= r.freeOrganised {
		return fmt.Errorf("%w: %d organised", ErrDailyLimit, day.Organised)
	}
	return nil
}

func (r Rules) CheckJoin(day Allowance) error {
	if day.Joined >= r.freeJoined {
		return fmt.Errorf("%w: %d joined", ErrDailyLimit, day.Joined)
	}
	return nil
}

// The game day ends at 21:00 UTC.
func GameDay(now time.Time) (time.Time, time.Time) {
	now = now.UTC()
	end := time.Date(now.Year(), now.Month(), now.Day(), 21, 0, 0, 0, time.UTC)
	if !now.Before(end) {
		end = end.AddDate(0, 0, 1)
	}
	return end.AddDate(0, 0, -1), end
}
