package loopmatches

import (
	"math"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/loops"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
)

type seat struct {
	account minigame.AccountID
	team    int
	queue   []loops.Command
	ack     uint32
	last    uint32
	heard   bool
}

type match struct {
	setup  minigame.Setup
	ground *planes.Ground
	battle *loops.Battle
	seats  []*seat
	hub    Teller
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
			pilot, heard = k, s.last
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
		for _, c := range commands {
			if s.heard && c.Seq <= s.last {
				continue
			}
			s.queue = append(s.queue, c)
			s.last, s.heard = c.Seq, true
		}
		if len(s.queue) > maxQueued {
			s.queue = s.queue[len(s.queue)-maxQueued:]
		}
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
	for k, s := range mt.seats {
		for len(s.queue) > 0 {
			mt.battle.Command(k, s.queue[0])
			s.ack = s.queue[0].Seq
			s.queue = s.queue[1:]
			if len(s.queue) <= maxBehind {
				break
			}
		}
	}
	mt.battle.Step(loops.Tick)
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
			Match: mt.setup.Match, Time: at, Ack: s.ack, Pilots: pilots, Laid: laid, Events: events, Watchers: watchers,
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
			Country: mt.setup.Teams[team].Country, Tiles: score.Tiles, Kills: score.Kills, Deaths: score.Deaths,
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
