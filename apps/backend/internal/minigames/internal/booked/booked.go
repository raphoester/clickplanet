package booked

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

const (
	checkEvery = 100 * time.Millisecond
	// How many checks a booked match waits for its players' practice matches to stop.
	freeChecks = 50
	// The wait between two writes of a played result doubles up to this.
	mostRecordWait = time.Minute
)

var (
	ErrBusy       = errors.New("a player plays another match")
	ErrUnknown    = errors.New("no such match runs here, nor was recorded")
	ErrPanicked   = errors.New("a booked match panicked")
	ErrNotWritten = errors.New("a booked match ended, but its result was never written")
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

// Pilots are where a booked match's players may fly already: a match of the minigame, or the practice.
type Pilots struct {
	Matches  Matches
	Practice Practice
}

type Booked struct {
	game    minigame.Minigame
	kind    records.Kind
	records Records
	pilots  Pilots
	clock   cptime.Clock

	mu      sync.Mutex
	pending []*run
	running map[minigame.MatchID]*run
	// The results played whose write has not landed yet: they answer Where meanwhile.
	ended map[minigame.MatchID]minigame.Ranking
}

type run struct {
	setup   minigame.Setup
	stop    context.CancelFunc
	stopped bool
}

type flight struct {
	ctx context.Context
	run *run
}

func New(game minigame.Minigame, kind records.Kind, records Records, pilots Pilots, clock cptime.Clock) *Booked {
	return &Booked{
		game: game, kind: kind, records: records, pilots: pilots, clock: clock,
		running: map[minigame.MatchID]*run{}, ended: map[minigame.MatchID]minigame.Ranking{},
	}
}

func (b *Booked) Book(ctx context.Context, setup minigame.Setup) error {
	if err := setup.Validate(); err != nil {
		return err //nolint:wrapcheck // the contract's own refusal.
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
	defer b.mu.Unlock()
	_, running := b.running[setup.Match]
	_, ended := b.ended[setup.Match]
	if running || ended {
		return nil
	}
	if slices.ContainsFunc(playersOf(setup), b.booked) {
		return fmt.Errorf("%w: match %s", ErrBusy, setup.Match)
	}
	b.pilots.Practice.Withdraw(playersOf(setup)...)
	setup.Seed = rand.Uint64() //nolint:gosec // a match's dice, not a secret.
	booked := &run{setup: setup}
	b.running[setup.Match] = booked
	b.pending = append(b.pending, booked)
	return nil
}

// Stop stops a booked match before its end: its players are free at once, and it is never recorded. A match that
// does not run here changes nothing.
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

// known: the match runs here, or ended with a result not written yet, which it answers.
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

// end frees the match's players and keeps its result until it is written.
func (b *Booked) end(r *run, ranking minigame.Ranking) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running[r.setup.Match] == r {
		delete(b.running, r.setup.Match)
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

// free waits for the players' practice matches, which Book withdrew them from, to stop.
func (b *Booked) free(ctx context.Context, setup minigame.Setup) error {
	for range freeChecks {
		if !slices.ContainsFunc(playersOf(setup), b.pilots.Matches.Playing) {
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

func playersOf(setup minigame.Setup) []minigame.AccountID {
	var players []minigame.AccountID
	for _, team := range setup.Teams {
		players = append(players, team.Players...)
	}
	return players
}

// play runs a booked match and writes its result. A panic in the match ends it as a failure: its players are free,
// and the clash that booked it learns it is lost.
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
	ranking, err := b.game.Play(f.ctx, setup)
	if err != nil && b.wasStopped(f.run) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("the booked match %s did not end: %w", setup.Match, err)
	}
	b.end(f.run, ranking)
	return b.write(ctx, records.Record{
		Match: setup.Match, Kind: b.kind, Province: setup.Province, Seed: setup.Seed,
		StartedAt: startedAt, EndedAt: b.clock.Now(), Ranking: ranking,
	}, failed)
}

// write writes a played result until it lands: a result is never dropped while the process runs. Each write is
// idempotent by the match's id.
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
