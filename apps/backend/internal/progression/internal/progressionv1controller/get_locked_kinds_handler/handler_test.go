package get_locked_kinds_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/levels"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/get_locked_kinds_handler"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

type keptLevels levels.ByAccount

func (k keptLevels) Levels(context.Context, []accounts.AccountID) (levels.ByAccount, error) {
	return levels.ByAccount(k), nil
}

func lockedOf(t *testing.T, kept keptLevels) []planetv1.BonusKind {
	t.Helper()

	res, err := get_locked_kinds_handler.New(kept).GetLockedKinds(t.Context(),
		connect.NewRequest(&progressionv1.GetLockedKindsRequest{AccountId: ada}))
	require.NoError(t, err)
	return res.Msg.GetKinds()
}

func TestTheKindsAboveTheAccountsLevelAreLocked(t *testing.T) {
	account, err := accounts.AccountIDOf(ada)
	require.NoError(t, err)

	assert.Equal(t, []planetv1.BonusKind{
		planetv1.BonusKind_BONUS_KIND_MINE, planetv1.BonusKind_BONUS_KIND_TRAP, planetv1.BonusKind_BONUS_KIND_RALLY,
	}, lockedOf(t, keptLevels{account: 10}))
}

func TestAnAccountWithNoLevelHasEveryRungLocked(t *testing.T) {
	assert.Len(t, lockedOf(t, keptLevels{}), len(levels.Ladder{}.Unlocks()))
}

func TestABadIDIsInvalid(t *testing.T) {
	_, err := get_locked_kinds_handler.New(keptLevels{}).GetLockedKinds(t.Context(),
		connect.NewRequest(&progressionv1.GetLockedKindsRequest{AccountId: "nope"}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
