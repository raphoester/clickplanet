package practice

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/live"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	checkEvery  = 100 * time.Millisecond
	seatsAtMost = 2
)

var (
	ErrClosed       = errors.New("the practice match is off on this server")
	ErrInMatch      = errors.New("the caller plays a match already")
	ErrNoCountry    = errors.New("a seat names the country it plays")
	ErrNotPlayable  = errors.New("no player may play for this country now")
	ErrFull         = errors.New("the practice match seats two pilots")
	ErrCountryTaken = errors.New("another pilot flies for this country")
	ErrRecordAfter  = errors.New("a match ended, but its record failed")
	ErrPanicked     = errors.New("a practice match panicked")
)

type Config struct {
	Enabled    bool
	Province   minigame.Province
	StartDelay time.Duration
}

type Recorder interface {
	Record(ctx context.Context, record records.Record) error
}

type Flags interface {
	Playable(ctx context.Context, country minigame.Country) (bool, error)
}

type Teller interface {
	Tell(account minigame.AccountID, event live.Event)
}

type Busy interface {
	Playing(account minigame.AccountID) bool
}

type AnyOf []Busy

func (a AnyOf) Playing(account minigame.AccountID) bool {
	for _, busy := range a {
		if busy.Playing(account) {
			return true
		}
	}
	return false
}

type Practice struct {
	config   Config
	game     minigame.Minigame
	kind     records.Kind
	recorder Recorder
	flags    Flags
	busy     Busy
	hub      Teller
	clock    cptime.Clock

	mu       sync.Mutex
	seats    []live.Seat
	startsAt *time.Time
	away     *cpcolls.Set[minigame.AccountID]
	flights  map[minigame.MatchID]*flight
}

type flight struct {
	teams     []minigame.Team
	stop      context.CancelFunc
	withdrawn bool
}

func New(
	config Config, game minigame.Minigame, kind records.Kind, recorder Recorder, flags Flags, busy Busy, hub Teller,
	clock cptime.Clock,
) *Practice {
	return &Practice{
		config: config, game: game, kind: kind, recorder: recorder, flags: flags, busy: busy, hub: hub, clock: clock,
		away: cpcolls.NewSet[minigame.AccountID](), flights: map[minigame.MatchID]*flight{},
	}
}

type Rooms []*Practice

func (r Rooms) Join(ctx context.Context, kind records.Kind, account minigame.AccountID, country minigame.Country) error {
	index := slices.IndexFunc(r, func(room *Practice) bool { return room.kind == kind })
	if index < 0 {
		return ErrClosed
	}
	p := r[index]
	if !p.config.Enabled {
		return ErrClosed
	}
	if country == "" {
		return ErrNoCountry
	}
	playable, err := p.flags.Playable(ctx, country)
	if err != nil {
		return fmt.Errorf("failed to learn whether %s is playable: %w", country, err)
	}
	if !playable {
		return ErrNotPlayable
	}
	// A move is one change across the rooms. Lock them in game order only
	// after planet answers, so simultaneous joins cannot win two seats.
	for _, room := range r {
		room.mu.Lock()
	}
	defer r.unlock()
	if p.busy.Playing(account) || slices.ContainsFunc(r, func(room *Practice) bool { return room.away.Contains(account) }) {
		return ErrInMatch
	}
	for _, room := range r {
		if room != p {
			room.leave(account)
		}
	}
	return p.join(account, country)
}

func (r Rooms) unlock() {
	for _, room := range r {
		room.mu.Unlock()
	}
}

func (p *Practice) join(account minigame.AccountID, country minigame.Country) error {
	at := slices.IndexFunc(p.seats, func(s live.Seat) bool { return s.Account == account })
	if slices.ContainsFunc(p.seats, func(s live.Seat) bool { return s.Account != account && s.Country == country }) {
		return ErrCountryTaken
	}
	if at < 0 && len(p.seats) >= seatsAtMost {
		return ErrFull
	}
	if at < 0 {
		p.seats = append(p.seats, live.Seat{Account: account, Country: country})
	} else {
		p.seats[at].Country = country
	}
	p.changed()
	return nil
}

func (p *Practice) Leave(account minigame.AccountID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.leave(account)
}

func (p *Practice) leave(account minigame.AccountID) {
	before := len(p.seats)
	p.seats = slices.DeleteFunc(p.seats, func(s live.Seat) bool { return s.Account == account })
	if len(p.seats) == before {
		return
	}
	p.changed()
	p.hub.Tell(account, p.state(account))
}

func (p *Practice) Withdraw(accounts ...minigame.AccountID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var gone []live.Seat
	p.seats = slices.DeleteFunc(p.seats, func(s live.Seat) bool {
		if slices.Contains(accounts, s.Account) {
			gone = append(gone, s)
			return true
		}
		return false
	})
	if len(gone) > 0 {
		p.changed()
	}
	for _, s := range gone {
		p.hub.Tell(s.Account, p.state(s.Account))
	}
	for _, f := range p.flights {
		for _, team := range f.teams {
			if slices.ContainsFunc(team.Players, func(a minigame.AccountID) bool { return slices.Contains(accounts, a) }) {
				f.withdrawn = true
				f.stop()
			}
		}
	}
}

func (p *Practice) State(account minigame.AccountID) live.Practice {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state(account)
}

func (p *Practice) state(account minigame.AccountID) live.Practice {
	return live.Practice{
		Kind:     p.kind,
		Open:     p.config.Enabled,
		Seated:   slices.ContainsFunc(p.seats, func(s live.Seat) bool { return s.Account == account }),
		Seats:    slices.Clone(p.seats),
		StartsAt: p.startsAt,
	}
}

func (p *Practice) changed() {
	switch {
	case len(p.teams()) < 2:
		p.startsAt = nil
	case p.startsAt == nil:
		at := p.clock.Now().Add(p.config.StartDelay)
		p.startsAt = &at
	}
	for _, s := range p.seats {
		p.hub.Tell(s.Account, p.state(s.Account))
	}
}

func (p *Practice) teams() []minigame.Team {
	var teams []minigame.Team
	for _, s := range p.seats {
		at := slices.IndexFunc(teams, func(t minigame.Team) bool { return t.Country == s.Country })
		if at < 0 {
			teams = append(teams, minigame.Team{Country: s.Country})
			at = len(teams) - 1
		}
		teams[at].Players = append(teams[at].Players, s.Account)
	}
	return teams
}

func (p *Practice) launch(ctx context.Context) (context.Context, minigame.Setup, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.startsAt == nil || p.clock.Now().Before(*p.startsAt) {
		return ctx, minigame.Setup{}, false
	}
	setup := minigame.Setup{
		Match: minigame.NewMatchID(), Teams: p.teams(), Province: p.config.Province,
		Seed: rand.Uint64(), //nolint:gosec // a match's dice, not a secret.
	}
	seated := p.seats
	p.seats = nil
	p.startsAt = nil
	for _, s := range seated {
		p.away.Add(s.Account)
		p.hub.Tell(s.Account, p.state(s.Account))
	}
	flying, stop := context.WithCancel(ctx)
	p.flights[setup.Match] = &flight{teams: setup.Teams, stop: stop}
	return flying, setup, true
}

func (p *Practice) back(setup minigame.Setup) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, team := range setup.Teams {
		for _, account := range team.Players {
			p.away.Delete(account)
		}
	}
	if f, ok := p.flights[setup.Match]; ok {
		f.stop()
		delete(p.flights, setup.Match)
	}
}

func (p *Practice) withdrawn(match minigame.MatchID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	f, ok := p.flights[match]
	return ok && f.withdrawn
}

func (p *Practice) play(ctx context.Context, setup minigame.Setup) (err error) {
	defer p.back(setup)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: match %s: %v", ErrPanicked, setup.Match, recovered)
		}
	}()
	startedAt := p.clock.Now()
	ranking, err := p.game.Play(ctx, setup)
	if err != nil && p.withdrawn(setup.Match) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("the practice match %s did not end: %w", setup.Match, err)
	}
	record := records.Record{
		Match: setup.Match, Kind: p.kind, Province: setup.Province, Seed: setup.Seed,
		StartedAt: startedAt, EndedAt: p.clock.Now(), Ranking: ranking,
	}
	if err := p.recorder.Record(context.WithoutCancel(ctx), record); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrRecordAfter, setup.Match, err)
	}
	return nil
}

func (r Rooms) Withdraw(accounts ...minigame.AccountID) {
	for _, room := range r {
		room.Withdraw(accounts...)
	}
}

type Runner struct {
	practice *Practice
	failed   func(err error)
}

func (p *Practice) Runner(failed func(err error)) Runner {
	return Runner{practice: p, failed: failed}
}

func (Runner) Name() string { return "minigames practice" }

func (r Runner) Run(ctx context.Context) {
	var matches sync.WaitGroup
	defer matches.Wait()
	ticker := time.NewTicker(checkEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			flying, setup, ok := r.practice.launch(ctx)
			if !ok {
				continue
			}
			matches.Go(func() {
				if err := r.practice.play(flying, setup); err != nil {
					r.failed(err)
				}
			})
		}
	}
}
