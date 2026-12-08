package rpc_progression_days

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/wallets"
)

type Progression interface {
	GetDaysPlayed(context.Context, *connect.Request[progressionv1.InternalGetDaysPlayedRequest],
	) (*connect.Response[progressionv1.InternalGetDaysPlayedResponse], error)
}

func New(progression Progression) Days {
	return Days{progression: progression}
}

type Days struct {
	progression Progression
}

var _ flagtime.Played = Days{}

func (d Days) DaysPlayed(ctx context.Context, account wallets.AccountID) (uint64, error) {
	res, err := d.progression.GetDaysPlayed(ctx, connect.NewRequest(&progressionv1.InternalGetDaysPlayedRequest{
		AccountId: uuid.UUID(account).String(),
	}))
	if err != nil {
		return 0, fmt.Errorf("progression did not say the days %s played: %w", account, err)
	}
	return res.Msg.GetDaysPlayed(), nil
}
