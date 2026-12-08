package rpc_planet_account_takes

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/takes_by_country"
)

type Planet interface {
	GetAccountTakes(
		ctx context.Context,
		req *connect.Request[planetv1.GetAccountTakesRequest],
	) (*connect.Response[planetv1.GetAccountTakesResponse], error)
}

// A page is a grouped scan of its accounts' ledger rows: seconds, not milliseconds.
const askTimeout = time.Minute

func New(planet Planet) *Reader {
	return &Reader{planet: planet}
}

type Reader struct {
	planet Planet
}

func (r *Reader) Ledger(ctx context.Context, bounds map[accounts.AccountID]takes_by_country.Bound) (takes_by_country.Ledger, error) {
	asked := make([]*planetv1.AccountBound, 0, len(bounds))
	for _, account := range slices.SortedFunc(maps.Keys(bounds), byID) {
		bound := &planetv1.AccountBound{AccountId: account.String()}
		if !bounds[account].End {
			bound.Before = proto.Uint64(uint64(bounds[account].Before))
		}
		asked = append(asked, bound)
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	res, err := r.planet.GetAccountTakes(ctx, connect.NewRequest(&planetv1.GetAccountTakesRequest{Accounts: asked}))
	if err != nil {
		return takes_by_country.Ledger{}, fmt.Errorf("failed to ask planet each account's takes: %w", err)
	}

	ledger := takes_by_country.Ledger{End: takes_by_country.Position(res.Msg.GetEnd()), Accounts: map[accounts.AccountID]takes_by_country.LedgerTakes{}}
	for _, answered := range res.Msg.GetAccounts() {
		account, read, err := takesOf(answered)
		if err != nil {
			return takes_by_country.Ledger{}, fmt.Errorf("planet answered %w", err)
		}
		ledger.Accounts[account] = read
	}
	return ledger, nil
}

func byID(a, b accounts.AccountID) int {
	return cmp.Compare(a.String(), b.String())
}

func takesOf(answered *planetv1.AccountTakes) (accounts.AccountID, takes_by_country.LedgerTakes, error) {
	account, err := accounts.AccountIDOf(answered.GetAccountId())
	if err != nil {
		return accounts.AccountID{}, takes_by_country.LedgerTakes{}, err //nolint:wrapcheck // the id is the whole answer.
	}
	read := takes_by_country.LedgerTakes{
		Takes:     make([]takes_by_country.Takes, 0, len(answered.GetTaken())),
		Forgotten: make([]takes_by_country.Forgotten, 0, len(answered.GetForgotten())),
	}
	for _, taken := range answered.GetTaken() {
		takes, err := takes_by_country.TakesOf(taken)
		if err != nil {
			return accounts.AccountID{}, takes_by_country.LedgerTakes{}, fmt.Errorf("the takes of %s: %w", account, err)
		}
		read.Takes = append(read.Takes, takes)
	}
	for _, event := range answered.GetForgotten() {
		_, forgotten, err := takes_by_country.ForgottenOf(event)
		if err != nil {
			return accounts.AccountID{}, takes_by_country.LedgerTakes{}, err //nolint:wrapcheck // it names the event.
		}
		read.Forgotten = append(read.Forgotten, forgotten)
	}
	return account, read, nil
}
