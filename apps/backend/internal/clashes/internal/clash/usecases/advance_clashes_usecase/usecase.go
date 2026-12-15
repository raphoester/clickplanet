// Package advance_clashes_usecase moves every clash between its lock and its end one step a tick, like the
// gamemaster's reconciler: each step asks planet or the minigames module, idempotently by an id it kept first, and
// keeps the answer. A step that gets no answer runs again at the next tick.
package advance_clashes_usecase

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Executor interface {
	Execute(ctx context.Context) error
}

type Clashes interface {
	Clash(ctx context.Context, id clash.ID) (*clash.Clash, error)
	Driven(ctx context.Context) ([]clash.Moving, error)
}

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

type Outbox interface {
	Record(ctx context.Context, events ...proto.Message) error
}

type Stores struct {
	Clashes Clashes
	Rules   Rules
	Outbox  Outbox
}

// Planet locks, gives back and moves the bets' tiles.
type Planet interface {
	HeldNear(ctx context.Context, account clash.AccountID, epicentre clash.TileID) (string, []clash.TileID, error)
	Lock(ctx context.Context, board string, held clash.BetLock) error
	Unlock(ctx context.Context, lock clash.LockID) error
	Transfer(ctx context.Context, id clash.ID, board string, locks []clash.LockID, awards []clash.Award, country clash.Country) error
	Positions(ctx context.Context, tiles []clash.TileID) (string, clash.Positions, error)
}

// Matches plays a clash's match under its id.
type Matches interface {
	Play(ctx context.Context, id clash.ID, board string, province uint32, teams []clash.Team) error
	Ranking(ctx context.Context, id clash.ID) ([]clash.Country, bool, error)
	Stop(ctx context.Context, id clash.ID) error
}

// Allegiances says the flag each player plays for now.
type Allegiances interface {
	CountryOf(ctx context.Context, account clash.AccountID) (clash.Country, error)
}

type Ports struct {
	Planet      Planet
	Matches     Matches
	Allegiances Allegiances
}

// Limits: Step bounds each clash's step, as no call it makes has a deadline of its own; Patience is how long a tick
// waits for its steps before the next, so a clash whose step hangs holds no other back.
type Limits struct {
	Step     time.Duration
	Patience time.Duration
}

func New(clashes clashtx.Runner, stores Stores, ports Ports, clock cptime.Clock, limits Limits) *UseCase {
	return &UseCase{
		clashes: clashes, stores: stores, ports: ports, clock: clock, limits: limits,
		retries: map[clash.ID]retry{}, running: cpcolls.NewSet[clash.ID](),
	}
}

type UseCase struct {
	clashes clashtx.Runner
	stores  Stores
	ports   Ports
	clock   cptime.Clock
	limits  Limits

	mu      sync.Mutex
	retries map[clash.ID]retry
	running *cpcolls.Set[clash.ID]
	failed  []error
	steps   sync.WaitGroup
}

// A clash's step fails this many times in a row before the reconciler waits between tries, at most longestWait: a
// cancel's tiles and a finished clash's bets stay locked while it waits.
const (
	freeRetries = 3
	longestWait = 15 * time.Second
)

// retry counts a clash's failures in one phase; a new phase starts again from none.
type retry struct {
	phase    clash.Phase
	failures int
	next     time.Time
}

// StepFailed: a clash's step failed, and how many times in a row; the reconciler tries it again at Next.
type StepFailed struct {
	Clash    clash.ID
	Phase    clash.Phase
	Failures int
	Next     time.Time
	Err      error
}

func (e StepFailed) Error() string {
	return fmt.Sprintf("clash %s, %s, failed %d times in a row: %v", e.Clash, e.Phase, e.Failures, e.Err)
}

func (e StepFailed) Unwrap() error { return e.Err }

var _ Executor = (*UseCase)(nil)

// Execute starts each clash's step in its own goroutine, one at a time per clash, and waits for them at most
// Patience. It returns every step that failed since the last call, as a StepFailed. Called with a context done, it
// waits for the steps still running, so the process stops with none.
func (u *UseCase) Execute(ctx context.Context) error {
	if ctx.Err() != nil {
		u.steps.Wait()
		return errors.Join(append(u.reported(), ctx.Err())...)
	}
	read, cancel := context.WithTimeout(ctx, u.limits.Step)
	moving, err := u.stores.Clashes.Driven(read)
	cancel()
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	started := u.launch(ctx, moving)
	select {
	case <-started:
	case <-time.After(u.limits.Patience):
	}
	return errors.Join(u.reported()...)
}

func (u *UseCase) launch(ctx context.Context, moving []clash.Moving) <-chan struct{} {
	u.mu.Lock()
	defer u.mu.Unlock()
	maps.DeleteFunc(u.retries, func(id clash.ID, r retry) bool {
		return !slices.Contains(moving, clash.Moving{Clash: id, Phase: r.phase})
	})
	var started sync.WaitGroup
	now := u.clock.Now()
	for _, one := range moving {
		if u.running.Contains(one.Clash) || now.Before(u.retries[one.Clash].next) {
			continue
		}
		u.running.Add(one.Clash)
		started.Add(1)
		u.steps.Add(1)
		go func() {
			defer u.steps.Done()
			defer started.Done()
			u.step(ctx, one)
		}()
	}
	done := make(chan struct{})
	go func() {
		started.Wait()
		close(done)
	}()
	return done
}

// step moves one clash on; a failure's wait counts from its end, so a step cut after Step waits its whole wait. A
// step that could not read its clash counts its failure in the phase the tick read, or the next tick clears its wait.
func (u *UseCase) step(ctx context.Context, one clash.Moving) {
	id := one.Clash
	step, cancel := context.WithTimeout(ctx, u.limits.Step)
	phase, err := u.advance(step, id)
	cancel()
	if phase == "" {
		phase = one.Phase
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.running.Delete(id)
	if err == nil {
		delete(u.retries, id)
		return
	}
	r := u.retries[id]
	if r.phase != phase {
		r = retry{phase: phase}
	}
	r.failures++
	r.next = u.clock.Now().Add(waitAfter(r.failures))
	u.retries[id] = r
	u.failed = append(u.failed, StepFailed{Clash: id, Phase: phase, Failures: r.failures, Next: r.next, Err: err})
}

func (u *UseCase) reported() []error {
	u.mu.Lock()
	defer u.mu.Unlock()
	failed := u.failed
	u.failed = nil
	return failed
}

func waitAfter(failures int) time.Duration {
	if failures <= freeRetries {
		return 0
	}
	return min(time.Second<<min(failures-freeRetries, 8), longestWait)
}

func (u *UseCase) advance(ctx context.Context, id clash.ID) (clash.Phase, error) {
	l, err := u.stores.Clashes.Clash(ctx, id)
	if err != nil {
		return "", err //nolint:wrapcheck // the store names the clash.
	}
	phase := l.Snapshot().Phase
	switch phase {
	case clash.PhaseLocking:
		return phase, u.lock(ctx, l)
	case clash.PhaseReopening, clash.PhaseCancelling:
		return phase, u.release(ctx, l)
	case clash.PhaseLocked:
		return phase, u.start(ctx, l)
	case clash.PhasePlaying:
		return phase, u.plan(ctx, l)
	case clash.PhaseSettling:
		return phase, u.settle(ctx, l)
	case clash.PhaseOpen, clash.PhaseFinished, clash.PhaseCancelled:
	}
	return phase, nil
}

// lock locks each bet's tiles: its holder's tiles nearest its epicentre, as many as its count. A bet whose holder holds
// fewer falls short, and the clash opens again once its locks are given back. A player who pledged another flag since
// it sat leaves first.
func (u *UseCase) lock(ctx context.Context, l *clash.Clash) error {
	snapshot := l.Snapshot()
	rules, err := u.stores.Rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	flags, err := u.flags(ctx, snapshot.Players)
	if err != nil {
		return err
	}
	if err := l.Unseat(flags, u.clock.Now()); err != nil {
		return err //nolint:wrapcheck // the clash says why.
	}
	if l.Snapshot().Phase != clash.PhaseLocking {
		return u.change(ctx, snapshot.ID, func(l *clash.Clash) error { return l.Unseat(flags, u.clock.Now()) })
	}
	for _, player := range l.Unheld() {
		held, ok := l.LockOf(player.Account)
		if !ok {
			board, tiles, err := u.ports.Planet.HeldNear(ctx, player.Account, player.Bet.Epicentre)
			if errors.Is(err, clash.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
				return u.cancel(ctx, snapshot.ID, clash.PlanetRefused)
			}
			if err != nil {
				return err //nolint:wrapcheck // the port names the account.
			}
			if uint32(len(tiles)) < player.Bet.Count { //nolint:gosec // a few thousand tiles at most.
				return u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
					return l.FallShort(player.Account, tiles)
				})
			}
			held = clash.BetLock{Lock: clash.NewLockID(), Account: player.Account, Tiles: tiles[:player.Bet.Count]}
			if err := u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
				return l.Hold(player.Account, held.Lock, held.Tiles)
			}); err != nil {
				return err
			}
		}
		err := u.ports.Planet.Lock(ctx, snapshot.Board, held)
		if errors.Is(err, clash.ErrPlanetRefused) {
			return u.refused(ctx, snapshot, player, held)
		}
		if err != nil {
			return err //nolint:wrapcheck // the port names the lock.
		}
		if err := u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
			return l.Confirm(held.Lock, u.clock.Now(), rules)
		}); err != nil {
			return err
		}
	}
	return u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
		l.Seal(u.clock.Now(), rules)
		return nil
	})
}

// refused: planet refused a bet's lock. A holder who holds fewer tiles than its bet falls short. Tiles that changed
// hands since the pick are picked again, for the next tick. The same tiles refused again mean the map takes no lock for
// now (an arena plays, a reset runs): the clash opens again, and no bet is short.
func (u *UseCase) refused(ctx context.Context, snapshot clash.Snapshot, player clash.Player, held clash.BetLock) error {
	board, tiles, err := u.ports.Planet.HeldNear(ctx, player.Account, player.Bet.Epicentre)
	if errors.Is(err, clash.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
		return u.cancel(ctx, snapshot.ID, clash.PlanetRefused)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the account.
	}
	if uint32(len(tiles)) < player.Bet.Count { //nolint:gosec // a few thousand tiles at most.
		return u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
			return l.FallShort(player.Account, tiles)
		})
	}
	pick := tiles[:player.Bet.Count]
	if sameTiles(pick, held.Tiles) {
		return u.change(ctx, snapshot.ID, func(l *clash.Clash) error { return l.Stop(clash.StoppedMapBusy) })
	}
	return u.change(ctx, snapshot.ID, func(l *clash.Clash) error {
		return l.Repick(player.Account, clash.NewLockID(), pick)
	})
}

func (u *UseCase) flags(ctx context.Context, players []clash.Player) (map[clash.AccountID]clash.Country, error) {
	flags := make(map[clash.AccountID]clash.Country, len(players))
	for _, player := range players {
		country, err := u.ports.Allegiances.CountryOf(ctx, player.Account)
		if err != nil {
			return nil, err //nolint:wrapcheck // the port names the account.
		}
		flags[player.Account] = country
	}
	return flags, nil
}

func sameTiles(a, b []clash.TileID) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// release stops the match of a clash cancelled while it might play, gives every lock kept back, then opens the clash
// again or ends its cancel: no bet unlocks while its match flies on.
func (u *UseCase) release(ctx context.Context, l *clash.Clash) error {
	snapshot := l.Snapshot()
	id := snapshot.ID
	if snapshot.StopMatch {
		if err := u.ports.Matches.Stop(ctx, id); err != nil {
			return err //nolint:wrapcheck // the port names the match.
		}
		if err := u.change(ctx, id, func(l *clash.Clash) error {
			l.MatchStopped()
			return nil
		}); err != nil {
			return err
		}
	}
	for _, held := range l.Holding() {
		if err := u.ports.Planet.Unlock(ctx, held.Lock); err != nil {
			return err //nolint:wrapcheck // the port names the lock.
		}
		if err := u.change(ctx, id, func(l *clash.Clash) error {
			l.Free(held.Lock)
			return nil
		}); err != nil {
			return err
		}
	}
	return u.change(ctx, id, func(l *clash.Clash) error {
		l.Release(u.clock.Now())
		return nil
	})
}

// start books the clash with the minigames module once its time came. A refused match cancels the clash.
func (u *UseCase) start(ctx context.Context, l *clash.Clash) error {
	if !l.Due(u.clock.Now()) {
		return nil
	}
	snapshot := l.Snapshot()
	err := u.ports.Matches.Play(ctx, snapshot.ID, snapshot.Board, snapshot.Province, l.Teams())
	if errors.Is(err, clash.ErrMatchRefused) {
		return u.cancel(ctx, snapshot.ID, clash.MatchLost)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the match.
	}
	return u.change(ctx, snapshot.ID, func(l *clash.Clash) error { return l.Start() })
}

// plan reads the clash's ranking once it ended, and plans who takes which tile. A match the minigames module lost, or
// a ranking that does not name the clash's countries, cancels the clash.
func (u *UseCase) plan(ctx context.Context, l *clash.Clash) error {
	snapshot := l.Snapshot()
	ranking, ended, err := u.ports.Matches.Ranking(ctx, snapshot.ID)
	if errors.Is(err, clash.ErrMatchLost) {
		return u.cancel(ctx, snapshot.ID, clash.MatchLost)
	}
	if err != nil || !ended {
		return err //nolint:wrapcheck // the port names the match.
	}
	board, positions, err := u.ports.Planet.Positions(ctx, l.Stakes())
	if errors.Is(err, clash.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
		return u.cancel(ctx, snapshot.ID, clash.PlanetRefused)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the tiles.
	}
	err = u.change(ctx, snapshot.ID, func(l *clash.Clash) error { return l.Plan(ranking, positions) })
	if errors.Is(err, clash.ErrRanking) {
		return u.cancel(ctx, snapshot.ID, clash.MatchLost)
	}
	return err
}

// settle asks planet to move the losers' tiles to the winners in one transfer, which frees every lock. Planet refusing
// it, its locks freed by a season reset or a new board, cancels the clash: nothing moved.
func (u *UseCase) settle(ctx context.Context, l *clash.Clash) error {
	snapshot := l.Snapshot()
	locks, awards, winner := l.Transfer()
	if len(locks) > 0 {
		err := u.ports.Planet.Transfer(ctx, snapshot.ID, snapshot.Board, locks, awards, winner)
		if errors.Is(err, clash.ErrPlanetRefused) {
			return u.cancel(ctx, snapshot.ID, clash.PlanetRefused)
		}
		if err != nil {
			return err //nolint:wrapcheck // the port names the transfer.
		}
	}
	return u.clashes.Run(ctx, func(ctx context.Context, tx *clashtx.Tx) error { //nolint:wrapcheck // the transaction says what failed.
		l, err := tx.Clash(ctx, snapshot.ID)
		if err != nil {
			return err //nolint:wrapcheck // the store names the clash.
		}
		now := u.clock.Now()
		if err := l.Finish(now); err != nil {
			return err //nolint:wrapcheck // the clash says why.
		}
		if err := tx.Keep(ctx, l); err != nil {
			return err //nolint:wrapcheck // the store names the clash.
		}
		ended := l.Snapshot()
		if err := u.stores.Outbox.Record(ctx, clashEnded(ended, now)); err != nil {
			return fmt.Errorf("failed to tell clash %s ended: %w", ended.ID, err)
		}
		return nil
	})
}

func (u *UseCase) cancel(ctx context.Context, id clash.ID, reason clash.CancelReason) error {
	return u.change(ctx, id, func(l *clash.Clash) error { return l.Cancel(reason, u.clock.Now()) })
}

func (u *UseCase) change(ctx context.Context, id clash.ID, change func(l *clash.Clash) error) error {
	return u.clashes.Change(ctx, id, change) //nolint:wrapcheck // the clash says why.
}

func clashEnded(ended clash.Snapshot, at time.Time) *clashesv1.ClashEnded {
	ranking := make([]string, 0, len(ended.Ranking))
	for _, country := range ended.Ranking {
		ranking = append(ranking, string(country))
	}
	gifts := make([]*clashesv1.Gift, 0, len(ended.Gifts))
	for _, gift := range ended.Gifts {
		gifts = append(gifts, &clashesv1.Gift{
			FromAccountId: gift.From.String(), ToAccountId: gift.To.String(), Tiles: gift.Tiles,
		})
	}
	return &clashesv1.ClashEnded{
		ClashId: ended.ID.String(), Board: ended.Board, ProvinceId: ended.Province, Ranking: ranking, Gifts: gifts,
		EndedAt: timestamppb.New(at),
	}
}
