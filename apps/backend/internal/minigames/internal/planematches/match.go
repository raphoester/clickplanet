package planematches

import (
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/inputs"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type seat struct {
	account minigame.AccountID
	team    int
	inputs  *inputs.Buffer[planes.Command]
}

type match struct {
	setup    minigame.Setup
	ground   *planes.Ground
	dogfight *planes.Dogfight
	seats    []*seat
	hub      Teller
	clock    cptime.Clock
	done     chan minigame.Ranking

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

func (mt *match) started(account minigame.AccountID) live.MatchStarted {
	teams := make([]minigame.Country, len(mt.setup.Teams))
	for k, team := range mt.setup.Teams {
		teams[k] = team.Country
	}
	pilots := make([]live.Pilot, len(mt.seats))
	plane := -1
	var heard uint32
	for k, s := range mt.seats {
		pilots[k] = live.Pilot{Account: s.account, Team: s.team}
		if s.account == account {
			plane, heard = k, s.inputs.Last()
		}
	}
	return live.MatchStarted{
		Match: mt.setup.Match, Province: mt.setup.Province, Grid: mt.ground.Grid, Cells: mt.ground.Cells,
		Teams: teams, Pilots: pilots, Plane: plane, Rules: mt.dogfight.Rules(), Owners: mt.dogfight.Owners(),
		Forts: mt.dogfight.Forts(), Pads: mt.dogfight.Pads(), Time: mt.matchTime(), Heard: heard,
	}
}

func (mt *match) matchTime() float64 {
	if mt.intro > 0 {
		return -mt.intro
	}
	return mt.dogfight.Time()
}

func (mt *match) receive(account minigame.AccountID, commands []planes.Command) {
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
		mt.intro = math.Max(0, mt.intro-planes.Tick)
		mt.snapshot()
		return
	}
	now := mt.clock.Now()
	for k, s := range mt.seats {
		mt.commands(k, s, now)
	}
	for range planes.TickSteps {
		mt.dogfight.Step(planes.Tick / planes.TickSteps)
	}
	mt.dogfight.Thaw()
	mt.snapshot()

	if mt.dogfight.Time() >= mt.dogfight.Rules().RoundSeconds {
		mt.finish()
	}
}

func (mt *match) commands(k int, s *seat, now time.Time) {
	turn := s.inputs.Next(now, mt.dogfight.Alive(k))
	if turn.Hold {
		mt.dogfight.Freeze(k)
	}
	for i, c := range turn.Commands {
		if i > 0 {
			for range planes.TickSteps {
				mt.dogfight.Advance(k, planes.Tick/planes.TickSteps)
			}
		}
		mt.dogfight.Command(k, c)
	}
}

func (mt *match) snapshot() {
	all := mt.dogfight.Planes()
	events := mt.dogfight.Events()
	time := mt.matchTime()
	watchers := mt.hub.Watchers(mt.setup.Match)
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, live.MatchTick{
			Match: mt.setup.Match, Time: time, Ack: s.inputs.Ack(), Planes: all, Events: events, Watchers: watchers,
		})
	}
	mt.hub.Show(mt.setup.Match, live.MatchTick{Match: mt.setup.Match, Time: time, Planes: all, Events: events, Watchers: watchers})
}

func (mt *match) finish() {
	scores := mt.dogfight.Scores()
	ranking := make(minigame.Ranking, 0, len(scores))
	for _, team := range planes.Rank(scores, mt.setup.Seed) {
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
