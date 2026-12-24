package create_clash_usecase

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	clashesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clashes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash/usecases/clashtx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Rules interface {
	Rules(ctx context.Context) (clash.Rules, error)
}

type Allowances interface {
	Allowance(ctx context.Context, account clash.AccountID, now time.Time) (clash.Allowance, error)
}

type Ports struct {
	Levels interface {
		LevelOf(ctx context.Context, account clash.AccountID) (uint32, error)
	}
	Allegiances interface {
		CountryOf(ctx context.Context, account clash.AccountID) (clash.Country, error)
	}
	Regions interface {
		RegionOf(ctx context.Context, organiser clash.AccountID, country clash.Country, province uint32) (clash.Region, error)
	}
	Tiles interface {
		HeldNear(ctx context.Context, account clash.AccountID, country clash.Country, epicentre clash.TileID) (string, []clash.TileID, error)
	}
}

type Outbox interface {
	Record(ctx context.Context, events ...proto.Message) error
}

type Stores struct {
	Rules      Rules
	Allowances Allowances
	Outbox     Outbox
}

type Request struct {
	Organiser  clash.AccountID
	Province   uint32
	Game       clash.Game
	TeamSize   uint32
	Count      uint32
	FixedBuyIn bool
}

func New(clashes clashtx.Runner, stores Stores, ports Ports, clock cptime.Clock) *UseCase {
	return &UseCase{clashes: clashes, stores: stores, ports: ports, clock: clock}
}

type UseCase struct {
	clashes clashtx.Runner
	stores  Stores
	ports   Ports
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, in Request) (clash.ID, error) {
	rules, err := u.stores.Rules.Rules(ctx)
	if err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the store says what it could not read.
	}
	level, err := u.ports.Levels.LevelOf(ctx, in.Organiser)
	if err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the port names the account.
	}
	if err := rules.CheckOrganiser(level); err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the rule says why.
	}
	country, err := u.ports.Allegiances.CountryOf(ctx, in.Organiser)
	if err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the port names the account.
	}
	if country == "" {
		return clash.ID{}, clash.ErrNoFlag
	}
	region, err := u.ports.Regions.RegionOf(ctx, in.Organiser, country, in.Province)
	if err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the port names the province.
	}
	held, err := u.held(ctx, in, country, region)
	if err != nil {
		return clash.ID{}, err
	}
	id, now := clash.NewID(), u.clock.Now()
	err = u.clashes.Run(ctx, func(ctx context.Context, tx *clashtx.Tx) error {
		if err := tx.Seat(ctx, in.Organiser, id, now); err != nil {
			return err //nolint:wrapcheck // the seat says why.
		}
		day, err := u.stores.Allowances.Allowance(ctx, in.Organiser, now)
		if err != nil {
			return err //nolint:wrapcheck // the store names the account.
		}
		if err := rules.CheckOrganise(day); err != nil {
			return err //nolint:wrapcheck // the rule says why.
		}
		opening := clash.OpeningBet{Count: in.Count, FixedBuyIn: in.FixedBuyIn}
		opened, err := clash.Open(id, in.Organiser, country, level, region, in.Game, in.TeamSize, opening, held, rules, now)
		if err != nil {
			return err //nolint:wrapcheck // the clash says why.
		}
		opened.SeatOn(in.Organiser, clash.NetworkOf(cpctx.RateLimitKey(ctx)))
		if err := tx.Keep(ctx, opened); err != nil {
			return err //nolint:wrapcheck // the store names the clash.
		}
		if err := u.stores.Outbox.Record(ctx, &clashesv1.ClashOpened{
			ClashId: id.String(), OrganiserAccountId: in.Organiser.String(), CountryId: string(country),
			Board: region.Board, ProvinceId: region.Province, Count: opened.Pot(), CreatedAt: timestamppb.New(now),
		}); err != nil {
			return fmt.Errorf("failed to tell clash %s opened: %w", id, err)
		}
		return nil
	})
	if err != nil {
		return clash.ID{}, err //nolint:wrapcheck // the transaction says what failed.
	}
	return id, nil
}

func (u *UseCase) held(ctx context.Context, in Request, country clash.Country, region clash.Region) ([]clash.TileID, error) {
	if in.Count == 0 {
		return nil, nil
	}
	board, tiles, err := u.ports.Tiles.HeldNear(ctx, in.Organiser, country, region.Centre)
	if err != nil {
		return nil, err //nolint:wrapcheck // the port names the account.
	}
	if board != region.Board {
		return nil, nil
	}
	return tiles, nil
}
