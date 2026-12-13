package set_bet_usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
)

type Rules interface {
	Rules(ctx context.Context) (lobby.Rules, error)
}

// Tiles says where tiles are on the board in play: a tile it does not know is on no board.
type Tiles interface {
	Positions(ctx context.Context, tiles []lobby.TileID) (string, lobby.Positions, error)
}

func New(lobbies lobbytx.Runner, rules Rules, tiles Tiles) *UseCase {
	return &UseCase{lobbies: lobbies, rules: rules, tiles: tiles}
}

// UseCase: the player sets its bet, around a tile of the lobby's board. Every ready mark is cleared.
type UseCase struct {
	lobbies lobbytx.Runner
	rules   Rules
	tiles   Tiles
}

func (u *UseCase) Execute(ctx context.Context, account lobby.AccountID, id lobby.ID, bet lobby.Bet) error {
	rules, err := u.rules.Rules(ctx)
	if err != nil {
		return err //nolint:wrapcheck // the store says what it could not read.
	}
	board, err := u.boardOf(ctx, bet.Epicentre)
	if err != nil {
		return err
	}
	return u.lobbies.Change(ctx, id, func(l *lobby.Lobby) error { return l.SetBet(account, bet, board, rules) }) //nolint:wrapcheck // the lobby says why.
}

func (u *UseCase) boardOf(ctx context.Context, epicentre lobby.TileID) (string, error) {
	if epicentre == 0 {
		return "", nil
	}
	board, positions, err := u.tiles.Positions(ctx, []lobby.TileID{epicentre})
	if errors.Is(err, lobby.ErrPlanetRefused) {
		return "", fmt.Errorf("%w: tile %d is on no board", lobby.ErrInvalidBet, epicentre)
	}
	if err != nil {
		return "", err //nolint:wrapcheck // the port names the tile.
	}
	if _, ok := positions.Position(epicentre); !ok {
		return "", fmt.Errorf("%w: tile %d is on no board", lobby.ErrInvalidBet, epicentre)
	}
	return board, nil
}
