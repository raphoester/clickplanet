package rpc_flags_credits

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
)

type Flags interface {
	GrantCredit(context.Context, *connect.Request[flagsv1.GrantCreditRequest],
	) (*connect.Response[flagsv1.GrantCreditResponse], error)
}

func New(flags Flags) Credits {
	return Credits{flags: flags}
}

// Credits asks the flags module to hold a purchase's flag time, as the credit coins:<purchase id>.
type Credits struct {
	flags Flags
}

var _ flagtime.Credits = Credits{}

func (c Credits) Hold(ctx context.Context, credit flagtime.Credit) error {
	_, err := c.flags.GrantCredit(ctx, connect.NewRequest(&flagsv1.GrantCreditRequest{
		CreditId:  "coins:" + credit.Purchase.String(),
		AccountId: uuid.UUID(credit.Account).String(),
		Period:    credit.Period.Theirs(),
		Source:    flagsv1.CreditSource_CREDIT_SOURCE_COINS,
	}))
	switch connect.CodeOf(err) {
	case connect.CodeInvalidArgument, connect.CodeAlreadyExists, connect.CodeFailedPrecondition:
		return fmt.Errorf("%w: %w", flagtime.ErrRefused, err)
	}
	if err != nil {
		return fmt.Errorf("the flags module did not hold purchase %s: %w", credit.Purchase, err)
	}
	return nil
}
