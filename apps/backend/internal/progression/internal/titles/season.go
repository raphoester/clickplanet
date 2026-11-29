package titles

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/finales"
)

// SeasonTitles are a season's ten titles, whatever its number: where the flag its Final Battle's fighters fought for
// placed, who took the most tiles in that battle, who fought it, and the season's best players. Each id names its
// season (season_<n>_gold), so a new season needs no code.
func SeasonTitles(season finales.Season) []Standalone {
	return []Standalone{
		SeasonPodium{season: season, place: 1},
		SeasonPodium{season: season, place: 2},
		SeasonPodium{season: season, place: 3},
		SeasonTop{season: season, place: 1},
		SeasonTop{season: season, place: 2},
		SeasonTop{season: season, place: 3},
		SeasonBattleTop{season: season, place: 1},
		SeasonBattleTop{season: season, place: 2},
		SeasonBattleTop{season: season, place: 3},
		SeasonVeteran{season: season},
	}
}

var seasonTitleID = regexp.MustCompile(`^season_(0|[1-9][0-9]*)_`)

// seasonTitleOf is the season title an id names, and its season, if it names one.
func seasonTitleOf(id ID) (Standalone, finales.Season, bool) {
	match := seasonTitleID.FindStringSubmatch(string(id))
	if match == nil {
		return nil, 0, false
	}
	number, err := strconv.ParseUint(match[1], 10, 32)
	if err != nil {
		return nil, 0, false
	}
	season := finales.Season(number)
	for _, title := range SeasonTitles(season) {
		if title.ID() == id {
			return title, season, true
		}
	}
	return nil, 0, false
}

// seasonsOf are the seasons whose titles are held, each once, the first first.
func seasonsOf(held IDs) []finales.Season {
	var seasons []finales.Season
	for _, id := range held {
		if _, season, ok := seasonTitleOf(id); ok {
			seasons = append(seasons, season)
		}
	}
	slices.Sort(seasons)
	return slices.Compact(seasons)
}

// SeasonPodium is Gold, Silver or Bronze: a fighter of the season's Final Battle whose flag placed 1st, 2nd or 3rd on
// the season's table.
type SeasonPodium struct {
	season finales.Season
	place  uint32
}

var podiumMetals = map[uint32]string{1: "Gold", 2: "Silver", 3: "Bronze"}

func (p SeasonPodium) ID() ID {
	return ID(fmt.Sprintf("season_%d_%s", p.season, strings.ToLower(podiumMetals[p.place])))
}

func (p SeasonPodium) Name() string {
	return fmt.Sprintf("Season %d %s", p.season, podiumMetals[p.place])
}

func (p SeasonPodium) Feat() string {
	return fmt.Sprintf("Fought the Final Battle for the flag in %s place", ordinal(p.place))
}

func (p SeasonPodium) EarnedBy(career Career) bool { return career.fights.PlacedIn(p.season, p.place) }

// SeasonTop is a player 1st, 2nd or 3rd on the season's board of players, fighter or not. No career earns it: the
// operator gives it once the season ends (AdminService/GrantSeasonTop), and the reconciliation never takes it back.
type SeasonTop struct {
	season finales.Season
	place  uint32
}

var ErrNoTopPlace = errors.New("a season's tops are its places 1, 2 and 3")

func SeasonTopOf(season finales.Season, place uint32) (SeasonTop, error) {
	if place < 1 || place > 3 {
		return SeasonTop{}, fmt.Errorf("%w, not %d", ErrNoTopPlace, place)
	}
	return SeasonTop{season: season, place: place}, nil
}

func (t SeasonTop) ID() ID { return ID(fmt.Sprintf("season_%d_top_%d", t.season, t.place)) }

func (t SeasonTop) Name() string { return fmt.Sprintf("Season %d Top %d", t.season, t.place) }

func (t SeasonTop) Feat() string {
	return fmt.Sprintf("Ranked %s of all players in Season %d", ordinal(t.place), t.season)
}

func (SeasonTop) EarnedBy(Career) bool { return false }

func (SeasonTop) Keepsake() {}

// SeasonBattleTop is a fighter who took the most, the 2nd most or the 3rd most tiles in the season's Final Battle,
// whatever its flag.
type SeasonBattleTop struct {
	season finales.Season
	place  uint32
}

func (t SeasonBattleTop) ID() ID {
	return ID(fmt.Sprintf("season_%d_battle_top_%d", t.season, t.place))
}

func (t SeasonBattleTop) Name() string {
	return fmt.Sprintf("Season %d Battle Top %d", t.season, t.place)
}

func (t SeasonBattleTop) Feat() string {
	if t.place == 1 {
		return "Took the most tiles in the Final Battle"
	}
	return fmt.Sprintf("Took the %s most tiles in the Final Battle", ordinal(t.place))
}

func (t SeasonBattleTop) EarnedBy(career Career) bool {
	return career.fights.RankedByTilesIn(t.season, t.place)
}

// SeasonVeteran is every fighter of the season's Final Battle, whatever its flag's place.
type SeasonVeteran struct {
	season finales.Season
}

func (v SeasonVeteran) ID() ID { return ID(fmt.Sprintf("season_%d_veteran", v.season)) }

func (v SeasonVeteran) Name() string { return fmt.Sprintf("Season %d Veteran", v.season) }

func (SeasonVeteran) Feat() string { return "Fought the Final Battle" }

func (v SeasonVeteran) EarnedBy(career Career) bool { return career.fights.FoughtIn(v.season) }

func ordinal(place uint32) string {
	return strconv.FormatUint(uint64(place), 10) + map[uint32]string{1: "st", 2: "nd", 3: "rd"}[place]
}
