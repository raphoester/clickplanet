package loopmatches

import (
	"math"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type seat struct {
	account minigame.AccountID
	team    int
	inputs  *inputs.Buffer[loops.Command]
}

type match struct {
	setup  minigame.Setup
	ground *planes.Ground
	battle *loops.Battle
	seats  []*seat
	hub    Teller
	clock  cptime.Clock
	done   chan minigame.Ranking

	mu    sync.Mutex
	intro float64
	over  bool
}

func (mt *match) start() {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, mt.started(s.account))
	}
}

func (mt *match) started(account minigame.AccountID) live.LoopStarted {
	teams := make([]minigame.Country, len(mt.setup.Teams))
	for k, team := range mt.setup.Teams {
		teams[k] = team.Country
	}
	pilots := make([]live.Pilot, len(mt.seats))
	pilot := -1
	var heard uint32
	for k, s := range mt.seats {
		pilots[k] = live.Pilot{Account: s.account, Team: s.team}
		if s.account == account {
			pilot, heard = k, s.inputs.Last()
		}
	}
	state := mt.battle.Pilots()
	trails := make([][]int, len(state))
	for k, p := range state {
		trails[k] = p.Trail
	}
	return live.LoopStarted{
		Match: mt.setup.Match, Province: mt.setup.Province, Grid: mt.ground.Grid, Cells: mt.ground.Cells,
		Teams: teams, Pilots: pilots, Pilot: pilot, Rules: mt.battle.Rules(), Owners: mt.battle.Owners(),
		Homes: mt.battle.Homes(), Trails: trails, Time: mt.matchTime(), Heard: heard,
	}
}

func (mt *match) matchTime() float64 {
	if mt.intro > 0 {
		return -mt.intro
	}
	return mt.battle.Time()
}

func (mt *match) receive(account minigame.AccountID, commands []loops.Command) {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	for _, s := range mt.seats {
		if s.account != account {
			continue
		}
		s.inputs.Receive(commands, mt.clock.Now())
	}
}

func (mt *match) tick() {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	if mt.over {
		return
	}
	if mt.intro > 0 {
		mt.intro = math.Max(0, mt.intro-loops.Tick)
		mt.snapshot()
		return
	}
	now := mt.clock.Now()
	for k, s := range mt.seats {
		turn := s.inputs.Next(now, mt.battle.Alive(k))
		if turn.Hold {
			mt.battle.Freeze(k)
		}
		for i, c := range turn.Commands {
			if i > 0 {
				mt.battle.Advance(k, loops.Tick)
			}
			mt.battle.Command(k, c)
		}
	}
	mt.battle.Step(loops.Tick)
	mt.battle.Thaw()
	mt.snapshot()
	if mt.battle.Time() >= mt.battle.Rules().RoundSeconds {
		mt.finish()
	}
}

func (mt *match) snapshot() {
	pilots := mt.battle.Pilots()
	laid := mt.battle.Laid()
	events := mt.battle.Events()
	at := mt.matchTime()
	watchers := mt.hub.Watchers(mt.setup.Match)
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, live.LoopTick{
			Match: mt.setup.Match, Time: at, Ack: s.inputs.Ack(), Pilots: pilots, Laid: laid, Events: events, Watchers: watchers,
		})
	}
	mt.hub.Show(mt.setup.Match, live.LoopTick{
		Match: mt.setup.Match, Time: at, Pilots: pilots, Laid: laid, Events: events, Watchers: watchers,
	})
}

func (mt *match) finish() {
	scores := mt.battle.Scores()
	ranking := make(minigame.Ranking, 0, len(scores))
	for _, team := range loops.Rank(scores, mt.setup.Seed) {
		score := scores[team]
		ranking = append(ranking, minigame.Standing{
			Country: mt.setup.Teams[team].Country, Tiles: score.Tiles, Kills: score.Kills, Deaths: score.Deaths, Lag: mt.lag(team),
		})
	}
	mt.over = true
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, live.MatchOver{Match: mt.setup.Match, Ranking: ranking})
	}
	mt.hub.Show(mt.setup.Match, live.MatchOver{Match: mt.setup.Match, Ranking: ranking})
	mt.hub.EndWatch(mt.setup.Match)
	mt.done <- ranking
}

func (mt *match) callOff() {
	mt.mu.Lock()
	defer mt.mu.Unlock()
	if mt.over {
		return
	}
	mt.over = true
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, live.MatchCalledOff{Match: mt.setup.Match})
	}
	mt.hub.Show(mt.setup.Match, live.MatchCalledOff{Match: mt.setup.Match})
	mt.hub.EndWatch(mt.setup.Match)
}

func (mt *match) lag(team int) []minigame.Lag {
	var out []minigame.Lag
	for _, s := range mt.seats {
		if s.team == team {
			out = append(out, s.inputs.Lag())
		}
	}
	return out
}
