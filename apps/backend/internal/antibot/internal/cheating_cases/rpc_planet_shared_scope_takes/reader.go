package rpc_planet_shared_scope_takes

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
)

type Planet interface {
	GetSharedScopeTakes(
		ctx context.Context,
		req *connect.Request[planetv1.GetSharedScopeTakesRequest],
	) (*connect.Response[planetv1.GetSharedScopeTakesResponse], error)
}

// Three passes over memory: under a second on production's 72 hours.
const askTimeout = 30 * time.Second

func New(planet Planet) *Reader {
	return &Reader{planet: planet}
}

type Reader struct {
	planet Planet
}

func (r *Reader) SharedScopeTakes(ctx context.Context, account cheating_cases.AccountID) (cheating_cases.Ledger, error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	res, err := r.planet.GetSharedScopeTakes(ctx,
		connect.NewRequest(&planetv1.GetSharedScopeTakesRequest{AccountId: account.String()}))
	if err != nil {
		return cheating_cases.Ledger{}, fmt.Errorf("failed to ask planet the takes beside the account: %w", err)
	}

	ledger := cheating_cases.Ledger{
		Since: res.Msg.GetSince().AsTime(), Until: res.Msg.GetUntil().AsTime(),
		Takes: make([]cheating_cases.LedgerTake, 0, len(res.Msg.GetTakes())),
	}
	for _, take := range res.Msg.GetTakes() {
		taker, err := cheating_cases.AccountIDOf(take.GetAccountId())
		if err != nil {
			return cheating_cases.Ledger{}, fmt.Errorf("planet answered a take of %w", err)
		}
		ledger.Takes = append(ledger.Takes, cheating_cases.LedgerTake{
			Account: taker, At: take.GetAt().AsTime(), Tile: take.GetTileId(), Flag: take.GetCountryId(),
			Scope: take.GetScope(), Board: take.GetBoard(),
		})
	}
	return ledger, nil
}
