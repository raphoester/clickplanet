package outbox_coins

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var _ stats.Coins = Coins{}

func New(outbox cpatomic.Outbox, clock cptime.Clock) Coins {
	return Coins{outbox: outbox, clock: clock}
}

// Coins speaks the coins module's words: the days an account played are a coins.v1.KeepDaysPlayed command, recorded in
// the transaction that counts the day.
type Coins struct {
	outbox cpatomic.Outbox
	clock  cptime.Clock
}

func (c Coins) KeepDaysPlayed(ctx context.Context, account accounts.AccountID, days uint64) error {
	return c.outbox.Record(ctx, &coinsv1.KeepDaysPlayed{ //nolint:wrapcheck // the use case names the change.
		AccountId: account.String(), DaysPlayed: days, DecidedAt: timestamppb.New(c.clock.Now()),
	})
}
