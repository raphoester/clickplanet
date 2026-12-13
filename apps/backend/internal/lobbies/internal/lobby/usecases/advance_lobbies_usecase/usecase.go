// Package advance_lobbies_usecase moves every lobby between its lock and its end one step a tick, like the
// gamemaster's reconciler: each step asks planet or the minigames module, idempotently by an id it kept first, and
// keeps the answer. A step that gets no answer runs again at the next tick.
package advance_lobbies_usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Executor interface {
	Execute(ctx context.Context) error
}

type Lobbies interface {
	Lobby(ctx context.Context, id lobby.ID) (*lobby.Lobby, error)
	Driven(ctx context.Context) ([]lobby.ID, error)
}

type Rules interface {
	Rules(ctx context.Context) (lobby.Rules, error)
}

type Outbox interface {
	Record(ctx context.Context, events ...proto.Message) error
}

type Stores struct {
	Lobbies Lobbies
	Rules   Rules
	Outbox  Outbox
}

// Planet locks, gives back and moves the bets' tiles.
type Planet interface {
	HeldNear(ctx context.Context, account lobby.AccountID, epicentre lobby.TileID) (string, []lobby.TileID, error)
	Lock(ctx context.Context, board string, held lobby.BetLock) error
	Unlock(ctx context.Context, lock lobby.LockID) error
	Transfer(ctx context.Context, id lobby.ID, board string, locks []lobby.LockID, awards []lobby.Award, country lobby.Country) error
	Positions(ctx context.Context, tiles []lobby.TileID) (string, lobby.Positions, error)
}

// Matches plays a lobby's battle under its id.
type Matches interface {
	Play(ctx context.Context, id lobby.ID, board string, province uint32, teams []lobby.Team) error
	Ranking(ctx context.Context, id lobby.ID) ([]lobby.Country, bool, error)
}

// Allegiances says the flag each player plays for now.
type Allegiances interface {
	CountryOf(ctx context.Context, account lobby.AccountID) (lobby.Country, error)
}

type Ports struct {
	Planet      Planet
	Matches     Matches
	Allegiances Allegiances
}

func New(lobbies lobbytx.Runner, stores Stores, ports Ports, clock cptime.Clock) *UseCase {
	return &UseCase{lobbies: lobbies, stores: stores, ports: ports, clock: clock}
}

type UseCase struct {
	lobbies lobbytx.Runner
	stores  Stores
	ports   Ports
	clock   cptime.Clock
}

var _ Executor = (*UseCase)(nil)

// Execute moves each lobby one step on. A lobby that fails does not hold the others back: every failure is returned.
func (u *UseCase) Execute(ctx context.Context) error {
	ids, err := u.stores.Lobbies.Driven(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	var failed []error
	for _, id := range ids {
		if err := u.advance(ctx, id); err != nil {
			failed = append(failed, fmt.Errorf("lobby %s: %w", id, err))
		}
	}
	return errors.Join(failed...)
}

func (u *UseCase) advance(ctx context.Context, id lobby.ID) error {
	l, err := u.stores.Lobbies.Lobby(ctx, id)
	if err != nil {
		return err //nolint:wrapcheck // the store names the lobby.
	}
	switch l.Snapshot().Phase {
	case lobby.PhaseLocking:
		return u.lock(ctx, l)
	case lobby.PhaseReopening, lobby.PhaseCancelling:
		return u.release(ctx, l)
	case lobby.PhaseLocked:
		return u.start(ctx, l)
	case lobby.PhasePlaying:
		return u.plan(ctx, l)
	case lobby.PhaseSettling:
		return u.settle(ctx, l)
	case lobby.PhaseOpen, lobby.PhaseFinished, lobby.PhaseCancelled:
	}
	return nil
}

// lock locks each bet's tiles: its holder's tiles nearest its epicentre, as many as its count. A bet whose holder holds
// fewer falls short, and the lobby opens again once its locks are given back. A player who pledged another flag since
// it sat leaves first.
func (u *UseCase) lock(ctx context.Context, l *lobby.Lobby) error {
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
		return err //nolint:wrapcheck // the lobby says why.
	}
	if l.Snapshot().Phase != lobby.PhaseLocking {
		return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error { return l.Unseat(flags, u.clock.Now()) })
	}
	for _, player := range l.Unheld() {
		held, ok := l.LockOf(player.Account)
		if !ok {
			board, tiles, err := u.ports.Planet.HeldNear(ctx, player.Account, player.Bet.Epicentre)
			if errors.Is(err, lobby.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
				return u.cancel(ctx, snapshot.ID, lobby.PlanetRefused)
			}
			if err != nil {
				return err //nolint:wrapcheck // the port names the account.
			}
			if uint32(len(tiles)) < player.Bet.Count { //nolint:gosec // a few thousand tiles at most.
				return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
					return l.FallShort(player.Account, uint32(len(tiles))) //nolint:gosec // fewer than a bet.
				})
			}
			held = lobby.BetLock{Lock: lobby.NewLockID(), Account: player.Account, Tiles: tiles[:player.Bet.Count]}
			if err := u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
				return l.Hold(player.Account, held.Lock, held.Tiles)
			}); err != nil {
				return err
			}
		}
		err := u.ports.Planet.Lock(ctx, snapshot.Board, held)
		if errors.Is(err, lobby.ErrPlanetRefused) {
			return u.refused(ctx, snapshot, player, held)
		}
		if err != nil {
			return err //nolint:wrapcheck // the port names the lock.
		}
		if err := u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
			return l.Confirm(held.Lock, u.clock.Now(), rules)
		}); err != nil {
			return err
		}
	}
	return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
		l.Seal(u.clock.Now(), rules)
		return nil
	})
}

// refused: planet refused a bet's lock. A holder who holds fewer tiles than its bet falls short. Tiles that changed
// hands since the pick are picked again, for the next tick. The same tiles refused again mean the map takes no lock for
// now (an arena plays, a reset runs): the lobby opens again, and no bet is short.
func (u *UseCase) refused(ctx context.Context, snapshot lobby.Snapshot, player lobby.Player, held lobby.BetLock) error {
	board, tiles, err := u.ports.Planet.HeldNear(ctx, player.Account, player.Bet.Epicentre)
	if errors.Is(err, lobby.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
		return u.cancel(ctx, snapshot.ID, lobby.PlanetRefused)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the account.
	}
	if uint32(len(tiles)) < player.Bet.Count { //nolint:gosec // a few thousand tiles at most.
		return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
			return l.FallShort(player.Account, uint32(len(tiles))) //nolint:gosec // fewer than a bet.
		})
	}
	pick := tiles[:player.Bet.Count]
	if sameTiles(pick, held.Tiles) {
		return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error { return l.Stop(lobby.StoppedMapBusy) })
	}
	return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error {
		return l.Repick(player.Account, lobby.NewLockID(), pick)
	})
}

func (u *UseCase) flags(ctx context.Context, players []lobby.Player) (map[lobby.AccountID]lobby.Country, error) {
	flags := make(map[lobby.AccountID]lobby.Country, len(players))
	for _, player := range players {
		country, err := u.ports.Allegiances.CountryOf(ctx, player.Account)
		if err != nil {
			return nil, err //nolint:wrapcheck // the port names the account.
		}
		flags[player.Account] = country
	}
	return flags, nil
}

func sameTiles(a, b []lobby.TileID) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// release gives every lock kept back, then opens the lobby again or ends its cancel.
func (u *UseCase) release(ctx context.Context, l *lobby.Lobby) error {
	id := l.Snapshot().ID
	for _, held := range l.Holding() {
		if err := u.ports.Planet.Unlock(ctx, held.Lock); err != nil {
			return err //nolint:wrapcheck // the port names the lock.
		}
		if err := u.change(ctx, id, func(l *lobby.Lobby) error {
			l.Free(held.Lock)
			return nil
		}); err != nil {
			return err
		}
	}
	return u.change(ctx, id, func(l *lobby.Lobby) error {
		l.Release(u.clock.Now())
		return nil
	})
}

// start books the battle with the minigames module once its time came. A refused match cancels the battle.
func (u *UseCase) start(ctx context.Context, l *lobby.Lobby) error {
	if !l.Due(u.clock.Now()) {
		return nil
	}
	snapshot := l.Snapshot()
	err := u.ports.Matches.Play(ctx, snapshot.ID, snapshot.Board, snapshot.Province, l.Teams())
	if errors.Is(err, lobby.ErrMatchRefused) {
		return u.cancel(ctx, snapshot.ID, lobby.MatchLost)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the match.
	}
	return u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error { return l.Start() })
}

// plan reads the battle's ranking once it ended, and plans who takes which tile. A match the minigames module lost, or
// a ranking that does not name the lobby's countries, cancels the battle.
func (u *UseCase) plan(ctx context.Context, l *lobby.Lobby) error {
	snapshot := l.Snapshot()
	ranking, ended, err := u.ports.Matches.Ranking(ctx, snapshot.ID)
	if errors.Is(err, lobby.ErrMatchLost) {
		return u.cancel(ctx, snapshot.ID, lobby.MatchLost)
	}
	if err != nil || !ended {
		return err //nolint:wrapcheck // the port names the match.
	}
	board, positions, err := u.ports.Planet.Positions(ctx, l.Stakes())
	if errors.Is(err, lobby.ErrPlanetRefused) || (err == nil && board != snapshot.Board) {
		return u.cancel(ctx, snapshot.ID, lobby.PlanetRefused)
	}
	if err != nil {
		return err //nolint:wrapcheck // the port names the tiles.
	}
	err = u.change(ctx, snapshot.ID, func(l *lobby.Lobby) error { return l.Plan(ranking, positions) })
	if errors.Is(err, lobby.ErrRanking) {
		return u.cancel(ctx, snapshot.ID, lobby.MatchLost)
	}
	return err
}

// settle asks planet to move the losers' tiles to the winners in one transfer, which frees every lock. Planet refusing
// it, its locks freed by a season reset or a new board, cancels the battle: nothing moved.
func (u *UseCase) settle(ctx context.Context, l *lobby.Lobby) error {
	snapshot := l.Snapshot()
	locks, awards, winner := l.Transfer()
	if len(locks) > 0 {
		err := u.ports.Planet.Transfer(ctx, snapshot.ID, snapshot.Board, locks, awards, winner)
		if errors.Is(err, lobby.ErrPlanetRefused) {
			return u.cancel(ctx, snapshot.ID, lobby.PlanetRefused)
		}
		if err != nil {
			return err //nolint:wrapcheck // the port names the transfer.
		}
	}
	return u.lobbies.Run(ctx, func(ctx context.Context, tx *lobbytx.Tx) error { //nolint:wrapcheck // the transaction says what failed.
		l, err := tx.Lobby(ctx, snapshot.ID)
		if err != nil {
			return err //nolint:wrapcheck // the store names the lobby.
		}
		now := u.clock.Now()
		if err := l.Finish(now); err != nil {
			return err //nolint:wrapcheck // the lobby says why.
		}
		if err := tx.Keep(ctx, l); err != nil {
			return err //nolint:wrapcheck // the store names the lobby.
		}
		ended := l.Snapshot()
		if err := u.stores.Outbox.Record(ctx, battleEnded(ended, now)); err != nil {
			return fmt.Errorf("failed to tell battle %s ended: %w", ended.ID, err)
		}
		return nil
	})
}

func (u *UseCase) cancel(ctx context.Context, id lobby.ID, reason lobby.CancelReason) error {
	return u.change(ctx, id, func(l *lobby.Lobby) error { return l.Cancel(reason, u.clock.Now()) })
}

func (u *UseCase) change(ctx context.Context, id lobby.ID, change func(l *lobby.Lobby) error) error {
	return u.lobbies.Change(ctx, id, change) //nolint:wrapcheck // the lobby says why.
}

func battleEnded(ended lobby.Snapshot, at time.Time) *lobbiesv1.BattleEnded {
	ranking := make([]string, 0, len(ended.Ranking))
	for _, country := range ended.Ranking {
		ranking = append(ranking, string(country))
	}
	gifts := make([]*lobbiesv1.Gift, 0, len(ended.Gifts))
	for _, gift := range ended.Gifts {
		gifts = append(gifts, &lobbiesv1.Gift{
			FromAccountId: gift.From.String(), ToAccountId: gift.To.String(), Tiles: gift.Tiles,
		})
	}
	return &lobbiesv1.BattleEnded{
		LobbyId: ended.ID.String(), Board: ended.Board, ProvinceId: ended.Province, Ranking: ranking, Gifts: gifts,
		EndedAt: timestamppb.New(at),
	}
}
