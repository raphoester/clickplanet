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
	// How many checks a booked match waits for its players' practice battles to stop.
	freeChecks = 50
)

var (
	ErrBusy    = errors.New("a player plays another match")
	ErrUnknown = errors.New("no such match runs here, nor was recorded")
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
	pending []minigame.Setup
	running map[minigame.MatchID]minigame.Setup
}

func New(game minigame.Minigame, kind records.Kind, records Records, pilots Pilots, clock cptime.Clock) *Booked {
	return &Booked{
		game: game, kind: kind, records: records, pilots: pilots, clock: clock,
		running: map[minigame.MatchID]minigame.Setup{},
	}
}

func (b *Booked) Book(ctx context.Context, setup minigame.Setup) error {
	if err := setup.Validate(); err != nil {
		return err //nolint:wrapcheck // the contract's own refusal.
	}
	if b.runs(setup.Match) {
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
	if _, ok := b.running[setup.Match]; ok {
		return nil
	}
	if slices.ContainsFunc(playersOf(setup), b.booked) {
		return fmt.Errorf("%w: match %s", ErrBusy, setup.Match)
	}
	b.pilots.Practice.Withdraw(playersOf(setup)...)
	setup.Seed = rand.Uint64() //nolint:gosec // a battle's dice, not a secret.
	b.running[setup.Match] = setup
	b.pending = append(b.pending, setup)
	return nil
}

func (b *Booked) booked(account minigame.AccountID) bool {
	for _, setup := range b.running {
		for _, team := range setup.Teams {
			if slices.Contains(team.Players, account) {
				return true
			}
		}
	}
	return false
}

func (b *Booked) Where(ctx context.Context, match minigame.MatchID) (minigame.Ranking, bool, error) {
	if b.runs(match) {
		return nil, false, nil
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

func (b *Booked) runs(match minigame.MatchID) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.running[match]
	return ok
}

func (b *Booked) due() []minigame.Setup {
	b.mu.Lock()
	defer b.mu.Unlock()
	due := b.pending
	b.pending = nil
	return due
}

func (b *Booked) over(match minigame.MatchID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.running, match)
}

// free waits for the players' practice battles, which Book withdrew them from, to stop.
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

func (b *Booked) play(ctx context.Context, setup minigame.Setup) error {
	defer b.over(setup.Match)
	if err := b.free(ctx, setup); err != nil {
		return err
	}
	startedAt := b.clock.Now()
	ranking, err := b.game.Play(ctx, setup)
	if err != nil {
		return fmt.Errorf("the booked match %s did not end: %w", setup.Match, err)
	}
	record := records.Record{
		Match: setup.Match, Kind: b.kind, Province: setup.Province, Seed: setup.Seed,
		StartedAt: startedAt, EndedAt: b.clock.Now(), Ranking: ranking,
	}
	if err := b.records.Record(context.WithoutCancel(ctx), record); err != nil {
		return fmt.Errorf("the booked match %s ended, but its record failed: %w", setup.Match, err)
	}
	return nil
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
			for _, setup := range r.booked.due() {
				matches.Go(func() {
					if err := r.booked.play(ctx, setup); err != nil {
						r.failed(err)
					}
				})
			}
		}
	}
}
