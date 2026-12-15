package rpc_planet_territories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books"
	"github.com/raphoester/clickplanet.lol-backend/internal/scoring/internal/books/usecases/close_round_usecase"
)

type Planet interface {
	GetTerritories(
		ctx context.Context,
		req *connect.Request[planetv1.GetTerritoriesRequest],
	) (*connect.Response[planetv1.GetTerritoriesResponse], error)
}

var ErrNoCountry = errors.New("the planet module answered tiles held, a transfer or a knock-out of no country")

const askTimeout = 2 * time.Second

func New(planet Planet) *Territories {
	return &Territories{planet: planet}
}

type Territories struct {
	planet Planet
}

var _ close_round_usecase.Territory = (*Territories)(nil)

func (t *Territories) Snapshot(ctx context.Context, transfersSince time.Time) (books.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	req := &planetv1.GetTerritoriesRequest{}
	if !transfersSince.IsZero() {
		req.TransfersSince = timestamppb.New(transfersSince)
	}
	res, err := t.planet.GetTerritories(ctx, connect.NewRequest(req))
	if err != nil {
		return books.Snapshot{}, fmt.Errorf("failed to ask the planet module what each country holds: %w", err)
	}

	held := make(map[books.Country]uint32, len(res.Msg.GetTerritories()))
	for _, territory := range res.Msg.GetTerritories() {
		if territory.GetCountryId() == "" {
			return books.Snapshot{}, ErrNoCountry
		}
		held[books.Country(territory.GetCountryId())] = territory.GetTiles()
	}
	out := make(map[books.Country]time.Time, len(res.Msg.GetKnockedOut()))
	for _, flag := range res.Msg.GetKnockedOut() {
		if flag.GetCountryId() == "" {
			return books.Snapshot{}, ErrNoCountry
		}
		out[books.Country(flag.GetCountryId())] = flag.GetKnockedOutAt().AsTime()
	}
	snapshot := books.Snapshot{Tiles: res.Msg.GetTiles(), Held: held, Out: out}
	if len(res.Msg.GetNetTransfers()) > 0 {
		snapshot.NetTransfers = make(map[books.Country]int64, len(res.Msg.GetNetTransfers()))
		for country, net := range res.Msg.GetNetTransfers() {
			if country == "" {
				return books.Snapshot{}, ErrNoCountry
			}
			snapshot.NetTransfers[books.Country(country)] = net
		}
	}
	return snapshot, nil
}
