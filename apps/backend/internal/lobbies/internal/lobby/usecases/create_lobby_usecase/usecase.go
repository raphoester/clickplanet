package create_lobby_usecase

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby/usecases/lobbytx"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type Rules interface {
	Rules(ctx context.Context) (lobby.Rules, error)
}

type Allowances interface {
	Allowance(ctx context.Context, account lobby.AccountID, now time.Time) (lobby.Allowance, error)
}

// What the use case asks other modules: the organiser's level and flag, and the region's ground.
type Ports struct {
	Levels interface {
		LevelOf(ctx context.Context, account lobby.AccountID) (uint32, error)
	}
	Allegiances interface {
		CountryOf(ctx context.Context, account lobby.AccountID) (lobby.Country, error)
	}
	Regions interface {
		RegionOf(ctx context.Context, organiser lobby.AccountID, province uint32) (lobby.Region, error)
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
	Organiser lobby.AccountID
	Province  uint32
	TeamSize  uint32
	Count     uint32
}

func New(lobbies lobbytx.Runner, stores Stores, ports Ports, clock cptime.Clock) *UseCase {
	return &UseCase{lobbies: lobbies, stores: stores, ports: ports, clock: clock}
}

// UseCase opens a lobby over a region the organiser holds most of. The organiser leaves the open lobby it waited in.
type UseCase struct {
	lobbies lobbytx.Runner
	stores  Stores
	ports   Ports
	clock   cptime.Clock
}

func (u *UseCase) Execute(ctx context.Context, in Request) (lobby.ID, error) {
	rules, err := u.stores.Rules.Rules(ctx)
	if err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the store says what it could not read.
	}
	level, err := u.ports.Levels.LevelOf(ctx, in.Organiser)
	if err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the port names the account.
	}
	if err := rules.CheckOrganiser(level); err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the rule says why.
	}
	country, err := u.ports.Allegiances.CountryOf(ctx, in.Organiser)
	if err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the port names the account.
	}
	region, err := u.ports.Regions.RegionOf(ctx, in.Organiser, in.Province)
	if err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the port names the province.
	}
	id, now := lobby.NewID(), u.clock.Now()
	err = u.lobbies.Run(ctx, func(ctx context.Context, tx *lobbytx.Tx) error {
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
		opened, err := lobby.Open(id, in.Organiser, country, region, in.TeamSize, in.Count, rules, now)
		if err != nil {
			return err //nolint:wrapcheck // the lobby says why.
		}
		if err := tx.Keep(ctx, opened); err != nil {
			return err //nolint:wrapcheck // the store names the lobby.
		}
		if err := u.stores.Outbox.Record(ctx, &lobbiesv1.LobbyCreated{
			LobbyId: id.String(), OrganiserAccountId: in.Organiser.String(), CountryId: string(country),
			Board: region.Board, ProvinceId: region.Province, Count: in.Count, CreatedAt: timestamppb.New(now),
		}); err != nil {
			return fmt.Errorf("failed to tell lobby %s opened: %w", id, err)
		}
		return nil
	})
	if err != nil {
		return lobby.ID{}, err //nolint:wrapcheck // the transaction says what failed.
	}
	return id, nil
}
