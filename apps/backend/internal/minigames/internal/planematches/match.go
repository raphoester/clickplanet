package planematches

import (
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/planes"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type seat struct {
	account  minigame.AccountID
	team     int
	queue    []planes.Command
	ack      uint32
	last     uint32
	heard    bool
	heardAt  time.Time
	held     int
	depth    int
	starved  int
	spare    int
	windowAt int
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
	now := mt.clock.Now()
	for _, s := range mt.seats {
		s.heardAt = now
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
			plane, heard = k, s.last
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
		s.heardAt = mt.clock.Now()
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
	if s.windowAt++; s.windowAt >= window {
		if s.starved >= 2 {
			s.depth = min(maxDepth, s.depth+1)
		} else if s.spare >= 2 && s.depth > 0 {
			s.depth--
		}
		s.windowAt, s.starved, s.spare = 0, 0, math.MaxInt
	}
	if len(s.queue) == 0 {
		s.starved++
		if s.held < maxHeld && now.Sub(s.heardAt) < onlineSeconds*time.Second {
			mt.dogfight.Freeze(k)
			s.held++
		}
		return
	}
	mt.apply(k, s)
	s.spare = min(s.spare, len(s.queue))
	if len(s.queue) > s.depth && (s.held > 0 || len(s.queue) > s.depth+2) {
		for range planes.TickSteps {
			mt.dogfight.Advance(k, planes.Tick/planes.TickSteps)
		}
		mt.apply(k, s)
		s.held = max(0, s.held-1)
	}
}

func (mt *match) apply(k int, s *seat) {
	c := s.queue[0]
	s.queue = s.queue[1:]
	mt.dogfight.Command(k, c)
	s.ack = c.Seq
}

func (mt *match) snapshot() {
	all := mt.dogfight.Planes()
	events := mt.dogfight.Events()
	time := mt.matchTime()
	watchers := mt.hub.Watchers(mt.setup.Match)
	for _, s := range mt.seats {
		mt.hub.Tell(s.account, live.MatchTick{
			Match: mt.setup.Match, Time: time, Ack: s.ack, Planes: all, Events: events, Watchers: watchers,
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

// callOff tells the pilots of a match that stops before its end that it counts for nothing.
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
