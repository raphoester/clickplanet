package finales

import (
	"errors"
	"fmt"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
)

type Season uint32

type Country string

type BookID string

type RoundID string

var (
	ErrNoBook    = errors.New("no book id")
	ErrNoRound   = errors.New("no round id")
	ErrNoCountry = errors.New("no country")
)

func BookIDOf(id string) (BookID, error) {
	if id == "" {
		return "", ErrNoBook
	}
	return BookID(id), nil
}

func (b BookID) String() string { return string(b) }

func RoundIDOf(id string) (RoundID, error) {
	if id == "" {
		return "", ErrNoRound
	}
	return RoundID(id), nil
}

func (r RoundID) String() string { return string(r) }

type Place struct {
	Country Country
	Rank    uint32
}

type Fighter struct {
	Account accounts.AccountID
	Country Country
	Tiles   uint64
}

type Result struct {
	Season   Season
	Table    []Place
	Fighters []Fighter
}

func (r Result) Fights() ([]Fight, error) {
	fights := make([]Fight, 0, len(r.Fighters))
	for _, fighter := range r.Fighters {
		fight, err := FightSnapshot{
			Account: fighter.Account, Season: r.Season, Country: fighter.Country, Rank: r.rankOf(fighter.Country),
			TilesRank: r.tilesRankOf(fighter),
		}.Restore()
		if err != nil {
			return nil, err
		}
		fights = append(fights, fight)
	}
	return fights, nil
}

func (r Result) rankOf(country Country) uint32 {
	at := slices.IndexFunc(r.Table, func(place Place) bool { return place.Country == country })
	if at < 0 {
		return 0
	}
	return r.Table[at].Rank
}

func (r Result) tilesRankOf(fighter Fighter) uint32 {
	var rank uint32 = 1
	for _, other := range r.Fighters {
		if other.Tiles > fighter.Tiles {
			rank++
		}
	}
	return rank
}

type FightSnapshot struct {
	Account accounts.AccountID
	Season  Season
	Country Country
	// The flag's place on the season's table; 0 when it is not on it.
	Rank uint32
	// The fighter's place among the finale's fighters by tiles taken; 0 for a fight recorded before it was kept.
	TilesRank uint32
}

func (s FightSnapshot) Restore() (Fight, error) {
	if s.Country == "" {
		return Fight{}, fmt.Errorf("%w: a fight of season %d", ErrNoCountry, s.Season)
	}
	return Fight{snapshot: s}, nil
}

// Fight is an account that took tiles in a season's finale, under the flag it took the most for.
type Fight struct {
	snapshot FightSnapshot
}

func (f Fight) TakeSnapshot() FightSnapshot { return f.snapshot }

func (f Fight) Account() accounts.AccountID { return f.snapshot.Account }

type Fights []Fight

// Seasons are the seasons fought, each once, the first first.
func (f Fights) Seasons() []Season {
	seasons := make([]Season, 0, len(f))
	for _, fight := range f {
		seasons = append(seasons, fight.snapshot.Season)
	}
	slices.Sort(seasons)
	return slices.Compact(seasons)
}

func (f Fights) FoughtIn(season Season) bool {
	return slices.ContainsFunc(f, func(fight Fight) bool { return fight.snapshot.Season == season })
}

func (f Fights) PlacedIn(season Season, rank uint32) bool {
	return slices.ContainsFunc(f, func(fight Fight) bool {
		return fight.snapshot.Season == season && fight.snapshot.Rank == rank
	})
}

func (f Fights) RankedByTilesIn(season Season, rank uint32) bool {
	return slices.ContainsFunc(f, func(fight Fight) bool {
		return fight.snapshot.Season == season && fight.snapshot.TilesRank == rank
	})
}
