package rpc_bonuses_levels

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/planetwords"
)

type Bonuses interface {
	KeepUnlocks(
		ctx context.Context,
		req *connect.Request[bonusesv1.KeepUnlocksRequest],
	) (*connect.Response[bonusesv1.KeepUnlocksResponse], error)
	PayLevelUp(
		ctx context.Context,
		req *connect.Request[bonusesv1.PayLevelUpRequest],
	) (*connect.Response[bonusesv1.PayLevelUpResponse], error)
}

var _ levels.Bonuses = Levels{}

func New(bonuses Bonuses) Levels {
	return Levels{bonuses: bonuses}
}

type Levels struct {
	bonuses Bonuses
}

func (l Levels) KeepUnlocks(ctx context.Context, account accounts.AccountID, kinds []levels.Kind, at time.Time) error {
	theirs, err := planetwords.BonusKinds(kinds)
	if err != nil {
		return err //nolint:wrapcheck // the sentinel names the kind.
	}
	_, err = l.bonuses.KeepUnlocks(ctx, connect.NewRequest(&bonusesv1.KeepUnlocksRequest{
		AccountId: account.String(), Kinds: theirs, DecidedAt: timestamppb.New(at),
	}))
	if refused(err) {
		return fmt.Errorf("%w: the unlocks of %s: %w", levels.ErrRefused, account, err)
	}
	if err != nil {
		return fmt.Errorf("the bonuses module did not keep the unlocks of %s: %w", account, err)
	}
	return nil
}

func (l Levels) PayLevelUp(ctx context.Context, account accounts.AccountID, level levels.Level, unlocked []levels.Kind) error {
	theirs, err := planetwords.BonusKinds(unlocked)
	if err != nil {
		return err //nolint:wrapcheck // the sentinel names the kind.
	}
	_, err = l.bonuses.PayLevelUp(ctx, connect.NewRequest(&bonusesv1.PayLevelUpRequest{
		GrantId: grantOf(account, level).String(), AccountId: account.String(), Level: uint32(level), Unlocked: theirs,
	}))
	if refused(err) {
		return fmt.Errorf("%w: the level-up of %s to %d: %w", levels.ErrRefused, account, level, err)
	}
	if err != nil {
		return fmt.Errorf("the bonuses module did not pay the level-up of %s to %d: %w", account, level, err)
	}
	return nil
}

func refused(err error) bool {
	code := connect.CodeOf(err)
	return code == connect.CodeInvalidArgument || code == connect.CodeFailedPrecondition
}

var levelUpGrants = uuid.MustParse("1e7e1a5c-0b5e-4c1e-9a7e-6c3e1d2b4f60")

// A level reached names one grant: told twice, or raised to again after a forget, it is paid once.
func grantOf(account accounts.AccountID, level levels.Level) uuid.UUID {
	name := binary.BigEndian.AppendUint32(append([]byte{}, account[:]...), uint32(level))
	return uuid.NewSHA1(levelUpGrants, name)
}
