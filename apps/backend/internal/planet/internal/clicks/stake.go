package clicks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type StakeID uuid.UUID

var NoStake StakeID

func (s StakeID) String() string { return uuid.UUID(s).String() }

var (
	ErrStaked        = errors.New("the tile is staked: only its stake changes it")
	ErrStakesOffMap  = errors.New("tiles are staked on the world's map alone, and it does not play")
	ErrTooFewTiles   = errors.New("the account holds fewer free tiles than its bet")
	ErrNoStakePlaces = errors.New("a tile of the stake has no place on the board")
)

type Award struct {
	Account cpsession.AccountID
	Tiles   []uint32
}

type Won struct {
	Account cpsession.AccountID
	Tiles   []Recolored
}

type Staking struct {
	Stake   StakeID
	Account cpsession.AccountID
	Tiles   []uint32
}

type Unstaking struct {
	Stake StakeID
	Tiles []uint32
}

type Settlement struct {
	Stake   StakeID
	Country string
	Kept    []uint32
	Awards  []Award
}

func NearestFirst(positions Positions, epicentre uint32, tiles []uint32) ([]uint32, error) {
	centre, ok := positions.Position(epicentre)
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrTileOutOfRange, epicentre)
	}
	type near struct {
		tile  uint32
		along float64
	}
	nears := make([]near, len(tiles))
	for i, tile := range tiles {
		at, ok := positions.Position(tile)
		if !ok {
			return nil, fmt.Errorf("%w: %d", ErrNoStakePlaces, tile)
		}
		nears[i] = near{tile: tile, along: at.X*centre.X + at.Y*centre.Y + at.Z*centre.Z}
	}
	slices.SortFunc(nears, func(a, b near) int {
		if c := cmp.Compare(b.along, a.along); c != 0 {
			return c
		}
		return cmp.Compare(a.tile, b.tile)
	})
	sorted := make([]uint32, len(nears))
	for i, n := range nears {
		sorted[i] = n.tile
	}
	return sorted, nil
}

type Divide func(positions Positions, losers []uint32) ([]Award, error)

type CommitSettle func(ctx context.Context, on Stage, won []Won, save func(context.Context) error) error

var ErrAwardsMismatch = errors.New("the awards do not give each lost tile once")
