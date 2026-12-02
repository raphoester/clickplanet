package record_stats_usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

type Stats interface {
	Record(ctx context.Context, account accounts.AccountID, change func(stats.Stats) stats.Stats) error
}

type Publisher interface {
	Publish(events ...proto.Message)
}

type UseCase struct {
	stats         Stats
	events        Publisher
	transactioner cpatomic.Transactioner
	coins         stats.Coins
}

func New(stats Stats, events Publisher, transactioner cpatomic.Transactioner, coins stats.Coins) *UseCase {
	return &UseCase{stats: stats, events: events, transactioner: transactioner, coins: coins}
}

type In struct {
	Account accounts.AccountID
	Change  func(stats.Stats) stats.Stats
}

// Execute records the change, and tells the coins the days played in its transaction when a day was added.
func (u *UseCase) Execute(ctx context.Context, in In) error {
	var before, after uint64
	change := func(kept stats.Stats) stats.Stats {
		changed := in.Change(kept)
		before, after = kept.DaysPlayed(), changed.DaysPlayed()
		return changed
	}
	if err := u.transactioner.InTx(ctx, func(ctx context.Context) error {
		if err := u.stats.Record(ctx, in.Account, change); err != nil {
			return fmt.Errorf("failed to record the stats: %w", err)
		}
		if after <= before {
			return nil
		}
		return u.coins.KeepDaysPlayed(ctx, in.Account, after) //nolint:wrapcheck // the coins' words name it.
	}); err != nil {
		return err //nolint:wrapcheck // each step named it.
	}

	u.events.Publish(&progressionv1.StatsChanged{AccountId: in.Account.String()})
	return nil
}
