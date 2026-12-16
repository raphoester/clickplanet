package flagmatches

import (
	"fmt"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/flags"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type input struct {
	queue []flags.Command
	ack   uint32
	last  uint32
	heard bool
}

type match struct {
	id       minigame.MatchID
	province minigame.Province
	seed     uint64
	grid     planes.Grid
	cells    []int32
	teams    []minigame.Country
	pilots   []live.Pilot
	hub      Teller

	mu     sync.Mutex
	out    sync.Mutex
	battle *flags.Battle
	inputs []input
	ticks  int
	over   bool
}

func newMatch(setup minigame.Setup, world []planes.WorldTile, spacing float64, rules flags.Rules, hub Teller) (*match, error) {
	teams := make([]minigame.Country, len(setup.Teams))
	var pilots []live.Pilot
	var sides []int
	for i, team := range setup.Teams {
		teams[i] = team.Country
		for _, account := range team.Players {
			pilots = append(pilots, live.Pilot{Account: account, Team: i})
			sides = append(sides, i)
		}
	}
	ground, err := planes.NewGround(world, spacing, len(pilots), rules.TilesPerPlayer)
	if err != nil {
		return nil, fmt.Errorf("failed to lay the match over province %d on %s: %w", setup.Province.ID, setup.Province.Board, err)
	}
	battle := flags.NewBattle(ground, sides, rules, setup.Seed)
	return &match{
		id: setup.Match, province: setup.Province, seed: setup.Seed, grid: ground.Grid, cells: battle.Cells(),
		teams: teams, pilots: pilots, hub: hub, battle: battle,
		inputs: make([]input, len(pilots)), ticks: -IntroSeconds * tickRate,
	}, nil
}

func (mt *match) pilot(account minigame.AccountID) int {
	return slices.IndexFunc(mt.pilots, func(p live.Pilot) bool { return p.Account == account })
}

func (mt *match) start() {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	for i, p := range mt.pilots {
		mt.hub.Tell(p.Account, mt.started(i))
	}
}

func (mt *match) started(pilot int) live.FlagStarted {
	var heard uint32
	if pilot >= 0 {
		heard = mt.inputs[pilot].last
	}
	return live.FlagStarted{
		Match: mt.id, Province: mt.province, Grid: mt.grid, Cells: mt.cells,
		Teams: mt.teams, Pilots: mt.pilots, Pilot: pilot, Rules: mt.battle.Rules(),
		State: mt.battle.StartState(), Time: mt.matchTime(), Heard: heard, Watching: pilot < 0,
	}
}

func (mt *match) matchTime() float64 {
	if mt.ticks < 0 {
		return float64(mt.ticks) * flags.Tick
	}
	return mt.battle.Time()
}

func (in *input) receive(commands []flags.Command) {
	for _, c := range commands {
		if in.heard && c.Seq <= in.last {
			continue
		}
		if len(in.queue) == maxQueued {
			// The prefix will play in one catch-up tick. Keep the first use
			// of each bonus. A second tap cannot refresh it in the same tick.
			var kept [flags.FirePickup + 1]bool
			for i, old := range in.queue {
				if old.Activate == flags.NoPickup || kept[old.Activate] {
					in.queue = slices.Delete(in.queue, i, i+1)
					break
				}
				kept[old.Activate] = true
			}
		}
		in.queue = append(in.queue, c)
		in.last, in.heard = c.Seq, true
	}
}

func (mt *match) tick() minigame.Ranking {
	mt.mu.Lock()
	mt.ticks++
	if mt.ticks > 0 {
		for i := range mt.inputs {
			in := &mt.inputs[i]
			for len(in.queue) > 0 {
				mt.battle.Command(i, in.queue[0])
				in.ack = in.queue[0].Seq
				in.queue = in.queue[1:]
				if len(in.queue) <= maxBehind {
					break
				}
			}
		}
		mt.battle.Step(flags.Tick)
	}
	state, now := mt.battle.State(), mt.matchTime()
	acks := make([]uint32, len(mt.inputs))
	for i := range mt.inputs {
		acks[i] = mt.inputs[i].ack
	}
	var ranking minigame.Ranking
	var ended live.Event
	// Count steps so rounding in the simulation's accumulated time cannot add a possession tick.
	if float64(mt.ticks)*flags.Tick >= mt.battle.Rules().RoundSeconds {
		ranking = mt.ranking(state.Scores)
		trails := make(map[minigame.Country][]flags.Point, len(mt.teams))
		for team, country := range mt.teams {
			trails[country] = mt.battle.BestTrail(team)
		}
		mt.over = true
		ended = live.MatchOver{Match: mt.id, Ranking: ranking, FlagTrails: trails}
	}
	mt.out.Lock()
	mt.mu.Unlock()
	defer mt.out.Unlock()
	tick := live.FlagTick{Match: mt.id, Time: now, State: state, Watchers: mt.hub.Watchers(mt.id)}
	told := make([]live.Told, len(mt.pilots))
	for i, p := range mt.pilots {
		tick.Ack = acks[i]
		told[i] = live.Told{Account: p.Account, Event: tick}
	}
	mt.hub.Fan(mt.id, tick, told)
	if ended != nil {
		mt.end(ended)
	}
	return ranking
}

func (mt *match) ranking(scores []flags.Score) minigame.Ranking {
	ranking := make(minigame.Ranking, 0, len(scores))
	for _, team := range flags.Rank(scores, mt.seed) {
		score := scores[team]
		ranking = append(ranking, minigame.Standing{
			Country: mt.teams[team], Tiles: score.Ticks, Kills: score.Best, Deaths: score.Interceptions,
		})
	}
	return ranking
}

func (mt *match) callOff() {
	mt.mu.Lock()
	if mt.over {
		mt.mu.Unlock()
		return
	}
	mt.over = true
	mt.out.Lock()
	mt.mu.Unlock()
	defer mt.out.Unlock()
	mt.end(live.MatchCalledOff{Match: mt.id})
}

func (mt *match) end(event live.Event) {
	for _, p := range mt.pilots {
		mt.hub.Tell(p.Account, event)
	}
	mt.hub.Show(mt.id, event)
	mt.hub.EndWatch(mt.id)
}
