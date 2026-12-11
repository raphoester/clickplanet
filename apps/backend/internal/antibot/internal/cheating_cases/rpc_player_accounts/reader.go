package rpc_player_accounts

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"

	playerv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/player/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
)

type Player interface {
	GetAccounts(
		ctx context.Context,
		req *connect.Request[playerv1.GetAccountsRequest],
	) (*connect.Response[playerv1.GetAccountsResponse], error)
}

const askTimeout = 10 * time.Second

func New(player Player) *Reader {
	return &Reader{player: player}
}

type Reader struct {
	player Player
}

// An account made at 0 is one auth did not answer: unknown, left out.
func (r *Reader) MadeAt(
	ctx context.Context, accounts []cheating_cases.AccountID,
) (map[cheating_cases.AccountID]time.Time, error) {
	ids := make([]string, len(accounts))
	for i, account := range accounts {
		ids[i] = account.String()
	}

	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	res, err := r.player.GetAccounts(ctx, connect.NewRequest(&playerv1.GetAccountsRequest{AccountIds: ids}))
	if err != nil {
		return nil, fmt.Errorf("failed to ask player when the accounts were made: %w", err)
	}

	made := make(map[cheating_cases.AccountID]time.Time, len(res.Msg.GetAccounts()))
	for _, answered := range res.Msg.GetAccounts() {
		account, err := cheating_cases.AccountIDOf(answered.GetAccountId())
		if err != nil {
			return nil, fmt.Errorf("player answered %w", err)
		}
		if at := answered.GetCreatedAtUnixMs(); at > 0 {
			made[account] = time.UnixMilli(at).UTC()
		}
	}
	return made, nil
}
