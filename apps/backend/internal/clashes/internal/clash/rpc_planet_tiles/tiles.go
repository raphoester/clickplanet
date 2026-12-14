package rpc_planet_tiles

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
)

// GetTiles answers at most this many tiles a call.
const tilesACall = 20_000

type Planet interface {
	GetHeldTilesOf(
		ctx context.Context, req *connect.Request[planetv1.GetHeldTilesOfRequest],
	) (*connect.Response[planetv1.GetHeldTilesOfResponse], error)
	LockTiles(
		ctx context.Context, req *connect.Request[planetv1.LockTilesRequest],
	) (*connect.Response[planetv1.LockTilesResponse], error)
	UnlockTiles(
		ctx context.Context, req *connect.Request[planetv1.UnlockTilesRequest],
	) (*connect.Response[planetv1.UnlockTilesResponse], error)
	TransferTiles(
		ctx context.Context, req *connect.Request[planetv1.TransferTilesRequest],
	) (*connect.Response[planetv1.TransferTilesResponse], error)
	GetTiles(
		ctx context.Context, req *connect.Request[planetv1.GetTilesRequest],
	) (*connect.Response[planetv1.GetTilesResponse], error)
}

func New(planet Planet) Tiles {
	return Tiles{planet: planet}
}

// Tiles asks planet to read, lock, give back and move a player's tiles. Each call is idempotent by its id.
type Tiles struct {
	planet Planet
}

// HeldNear is every tile the account holds and no lock holds, the nearest the epicentre first, and the board they are on.
func (t Tiles) HeldNear(ctx context.Context, account clash.AccountID, epicentre clash.TileID) (string, []clash.TileID, error) {
	res, err := t.planet.GetHeldTilesOf(ctx, connect.NewRequest(&planetv1.GetHeldTilesOfRequest{
		HolderAccountId: account.String(), NearTileId: uint32(epicentre),
	}))
	if refused(err) {
		return "", nil, fmt.Errorf("%w: the tiles of account %s: %w", clash.ErrPlanetRefused, account, err)
	}
	if err != nil {
		return "", nil, fmt.Errorf("failed to ask planet for the tiles of account %s: %w", account, err)
	}
	tiles := make([]clash.TileID, 0, len(res.Msg.GetTileIds()))
	for _, tile := range res.Msg.GetTileIds() {
		tiles = append(tiles, clash.TileID(tile))
	}
	return res.Msg.GetBoard(), tiles, nil
}

func (t Tiles) Lock(ctx context.Context, board string, held clash.BetLock) error {
	ids := make([]uint32, 0, len(held.Tiles))
	for _, tile := range held.Tiles {
		ids = append(ids, uint32(tile))
	}
	_, err := t.planet.LockTiles(ctx, connect.NewRequest(&planetv1.LockTilesRequest{
		LockId: held.Lock.String(), HolderAccountId: held.Account.String(), Board: board, TileIds: ids,
	}))
	if refused(err) {
		return fmt.Errorf("%w: lock %s: %w", clash.ErrPlanetRefused, held.Lock, err)
	}
	if err != nil {
		return fmt.Errorf("failed to ask planet for lock %s: %w", held.Lock, err)
	}
	return nil
}

func (t Tiles) Unlock(ctx context.Context, lock clash.LockID) error {
	if _, err := t.planet.UnlockTiles(ctx, connect.NewRequest(&planetv1.UnlockTilesRequest{
		LockId: lock.String(),
	})); err != nil {
		return fmt.Errorf("failed to ask planet to give lock %s back: %w", lock, err)
	}
	return nil
}

func (t Tiles) Transfer(
	ctx context.Context, id clash.ID, board string, locks []clash.LockID, awards []clash.Award, country clash.Country,
) error {
	lockIDs := make([]string, 0, len(locks))
	for _, lock := range locks {
		lockIDs = append(lockIDs, lock.String())
	}
	var items []*planetv1.TileTransfer
	for _, award := range awards {
		for _, tile := range award.Tiles {
			items = append(items, &planetv1.TileTransfer{
				TileId: uint32(tile), ToAccountId: award.Account.String(), ToCountryId: string(country),
			})
		}
	}
	_, err := t.planet.TransferTiles(ctx, connect.NewRequest(&planetv1.TransferTilesRequest{
		TransferId: id.String(), LockIds: lockIDs, Board: board, Items: items,
	}))
	if refused(err) {
		return fmt.Errorf("%w: the transfer of clash %s: %w", clash.ErrPlanetRefused, id, err)
	}
	if err != nil {
		return fmt.Errorf("failed to ask planet to move the tiles of clash %s: %w", id, err)
	}
	return nil
}

// Positions are where the tiles are on the board in play, and the board's name.
func (t Tiles) Positions(ctx context.Context, tiles []clash.TileID) (string, clash.Positions, error) {
	positions := Positions{}
	board := ""
	for start := 0; start < len(tiles); start += tilesACall {
		ids := make([]uint32, 0, tilesACall)
		for _, tile := range tiles[start:min(start+tilesACall, len(tiles))] {
			ids = append(ids, uint32(tile))
		}
		res, err := t.planet.GetTiles(ctx, connect.NewRequest(&planetv1.GetTilesRequest{TileIds: ids}))
		if refused(err) {
			return "", nil, fmt.Errorf("%w: the places of %d tiles: %w", clash.ErrPlanetRefused, len(ids), err)
		}
		if err != nil {
			return "", nil, fmt.Errorf("failed to ask planet where %d tiles are: %w", len(ids), err)
		}
		board = res.Msg.GetBoard()
		for _, tile := range res.Msg.GetTiles() {
			at := tile.GetPoint()
			positions[clash.TileID(tile.GetTileId())] = clash.Vec3{X: at.GetX(), Y: at.GetY(), Z: at.GetZ()}
		}
	}
	return board, positions, nil
}

type Positions map[clash.TileID]clash.Vec3

func (p Positions) Position(tile clash.TileID) (clash.Vec3, bool) {
	at, ok := p[tile]
	return at, ok
}

// Planet answers a call it will never take as FailedPrecondition or InvalidArgument; any other error may pass next time.
func refused(err error) bool {
	code := connect.CodeOf(err)
	return err != nil && (code == connect.CodeFailedPrecondition || code == connect.CodeInvalidArgument)
}
