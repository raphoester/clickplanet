package booked

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	checkEvery     = 100 * time.Millisecond
	freeChecks     = 50
	mostRecordWait = time.Minute
)

var (
	ErrBusy       = errors.New("a player plays another match")
	ErrUnknown    = errors.New("no such match runs here, nor was recorded")
	ErrPanicked   = errors.New("a booked match panicked")
	ErrNotWritten = errors.New("a booked match ended, but its result was never written")
	ErrNoGame     = errors.New("no such game is booked here")
)

type Records interface {
	Record(ctx context.Context, record records.Record) error
	Ranking(ctx context.Context, match minigame.MatchID) (minigame.Ranking, error)
}

type Matches interface {
	Playing(account minigame.AccountID) bool
}

type Practice interface {
	Withdraw(accounts ...minigame.AccountID)
}

type Game struct {
	Kind     records.Kind
	Minigame minigame.Minigame
	Matches  Matches
}

type Booked struct {
	games    []Game
	records  Records
	practice Practice
	clock    cptime.Clock

	mu      sync.Mutex
	pending []*run
	running map[minigame.MatchID]*run
	ended   map[minigame.MatchID]minigame.Ranking
	recent  map[minigame.MatchID]recentMatch
}

type run struct {
	game       Game
	setup      minigame.Setup
	stop       context.CancelFunc
	stopped    bool
	unreported map[minigame.AccountID]Seat
}

type flight struct {
	ctx context.Context
	run *run
}

func New(games []Game, records Records, practice Practice, clock cptime.Clock) *Booked {
	return &Booked{
		games: games, records: records, practice: practice, clock: clock,
		running: map[minigame.MatchID]*run{}, ended: map[minigame.MatchID]minigame.Ranking{},
		recent: map[minigame.MatchID]recentMatch{},
	}
}

func (b *Booked) Book(ctx context.Context, kind records.Kind, setup minigame.Setup) error {
	if err := setup.Validate(); err != nil {
		return err //nolint:wrapcheck // the contract's own refusal.
	}
	k := slices.IndexFunc(b.games, func(game Game) bool { return game.Kind == kind })
	if k < 0 {
		return fmt.Errorf("%w: %q", ErrNoGame, kind)
	}
	if _, known := b.known(setup.Match); known {
		return nil
	}
	recorded, err := b.records.Ranking(ctx, setup.Match)
	if err != nil {
		return fmt.Errorf("failed to read whether match %s was played: %w", setup.Match, err)
	}
	if len(recorded) > 0 {
		return nil
	}
	b.mu.Lock()
	_, running := b.running[setup.Match]
	_, ended := b.ended[setup.Match]
	if running || ended {
		b.mu.Unlock()
		return nil
	}
	if slices.ContainsFunc(playersOf(setup), b.booked) {
		b.mu.Unlock()
		return fmt.Errorf("%w: match %s", ErrBusy, setup.Match)
	}
	setup.Seed = rand.Uint64() //nolint:gosec // a match's dice, not a secret.
	booked := &run{game: b.games[k], setup: setup}
	b.running[setup.Match] = booked
	b.mu.Unlock()

	// Reserve the players before touching the rooms. A join checks the
	// reservation while holding the room locks, including during setup.
	b.practice.Withdraw(playersOf(setup)...)
	b.mu.Lock()
	defer b.mu.Unlock()
	if !booked.stopped {
		b.pending = append(b.pending, booked)
	}
	return nil
}

func (b *Booked) Playing(account minigame.AccountID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.booked(account)
}

func (b *Booked) Stop(match minigame.MatchID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	stopped, ok := b.running[match]
	if !ok {
		return
	}
	stopped.stopped = true
	if stopped.stop != nil {
		stopped.stop()
	}
	delete(b.running, match)
	b.pending = slices.DeleteFunc(b.pending, func(r *run) bool { return r == stopped })
}

func (b *Booked) booked(account minigame.AccountID) bool {
	for _, r := range b.running {
		for _, team := range r.setup.Teams {
			if slices.Contains(team.Players, account) {
				return true
			}
		}
	}
	return false
}

func (b *Booked) Where(ctx context.Context, match minigame.MatchID) (minigame.Ranking, bool, error) {
	if ranking, known := b.known(match); known {
		return ranking, len(ranking) > 0, nil
	}
	ranking, err := b.records.Ranking(ctx, match)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read match %s: %w", match, err)
	}
	if len(ranking) == 0 {
		return nil, false, fmt.Errorf("%w: %s", ErrUnknown, match)
	}
	return ranking, true, nil
}

func (b *Booked) known(match minigame.MatchID) (minigame.Ranking, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ranking, ok := b.ended[match]; ok {
		return slices.Clone(ranking), true
	}
	_, ok := b.running[match]
	return nil, ok
}

func (b *Booked) due(ctx context.Context) []flight {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.clock.Now()
	maps.DeleteFunc(b.recent, func(_ minigame.MatchID, m recentMatch) bool { return !now.Before(m.until) })
	due := make([]flight, 0, len(b.pending))
	for _, r := range b.pending {
		flying, stop := context.WithCancel(ctx)
		r.stop = stop
		due = append(due, flight{ctx: flying, run: r})
	}
	b.pending = nil
	return due
}

func (b *Booked) wasStopped(r *run) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return r.stopped
}

func (b *Booked) end(r *run, ranking minigame.Ranking) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running[r.setup.Match] == r {
		delete(b.running, r.setup.Match)
		if len(r.unreported) > 0 {
			b.recent[r.setup.Match] = recentMatch{until: b.clock.Now().Add(time.Minute), unreported: r.unreported}
		}
	}
	b.ended[r.setup.Match] = ranking
}

func (b *Booked) over(r *run) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r.stop()
	if b.running[r.setup.Match] == r {
		delete(b.running, r.setup.Match)
	}
}

func (b *Booked) written(match minigame.MatchID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.ended, match)
}

func (b *Booked) free(ctx context.Context, setup minigame.Setup) error {
	for range freeChecks {
		if !slices.ContainsFunc(playersOf(setup), b.playing) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("the booked match %s never started: %w", setup.Match, ctx.Err())
		case <-time.After(checkEvery):
		}
	}
	return fmt.Errorf("%w: match %s", ErrBusy, setup.Match)
}

func (b *Booked) playing(account minigame.AccountID) bool {
	return slices.ContainsFunc(b.games, func(game Game) bool { return game.Matches.Playing(account) })
}

func playersOf(setup minigame.Setup) []minigame.AccountID {
	var players []minigame.AccountID
	for _, team := range setup.Teams {
		players = append(players, team.Players...)
	}
	return players
}

func (b *Booked) play(ctx context.Context, f flight, failed func(err error)) (err error) {
	setup := f.run.setup
	defer b.over(f.run)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: match %s: %v", ErrPanicked, setup.Match, recovered)
		}
	}()
	if err := b.free(f.ctx, setup); err != nil {
		if b.wasStopped(f.run) {
			return nil
		}
		return err
	}
	startedAt := b.clock.Now()
	b.openReports(f.run)
	ranking, err := f.run.game.Minigame.Play(f.ctx, setup)
	if err != nil && b.wasStopped(f.run) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("the booked match %s did not end: %w", setup.Match, err)
	}
	b.end(f.run, ranking)
	return b.write(ctx, records.Record{
		Match: setup.Match, Kind: f.run.game.Kind, Province: setup.Province, Seed: setup.Seed,
		StartedAt: startedAt, EndedAt: b.clock.Now(), Ranking: ranking,
	}, failed)
}

func (b *Booked) write(ctx context.Context, record records.Record, failed func(err error)) error {
	wait := checkEvery
	for {
		err := b.records.Record(context.WithoutCancel(ctx), record)
		if err == nil {
			b.written(record.Match)
			return nil
		}
		failed(fmt.Errorf("the booked match %s ended, but its result's write failed, tried again in %s: %w",
			record.Match, wait, err))
		select {
		case <-ctx.Done():
			return fmt.Errorf("%w: match %s: %w", ErrNotWritten, record.Match, ctx.Err())
		case <-time.After(wait):
		}
		wait = min(wait*2, mostRecordWait)
	}
}

type Runner struct {
	booked *Booked
	failed func(err error)
}

func (b *Booked) Runner(failed func(err error)) Runner {
	return Runner{booked: b, failed: failed}
}

func (Runner) Name() string { return "minigames booked matches" }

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
			for _, f := range r.booked.due(ctx) {
				matches.Go(func() {
					if err := r.booked.play(ctx, f, r.failed); err != nil {
						r.failed(err)
					}
				})
			}
		}
	}
}
