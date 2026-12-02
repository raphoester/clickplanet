package rpc_bonuses_unlocks_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/rpc_bonuses_unlocks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type bonuses struct {
	asked []string
	kinds []planetv1.BonusKind
}

func (b *bonuses) GetUnlockedKinds(
	_ context.Context, req *connect.Request[bonusesv1.GetUnlockedKindsRequest],
) (*connect.Response[bonusesv1.GetUnlockedKindsResponse], error) {
	b.asked = append(b.asked, req.Msg.GetAccountId())
	return connect.NewResponse(&bonusesv1.GetUnlockedKindsResponse{Kinds: b.kinds}), nil
}

func TestTheKindsTheBonusesSayUnlockedAreReadInTheCoinsWords(t *testing.T) {
	ada := uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11")
	asked := &bonuses{kinds: []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_REFILL, planetv1.BonusKind_BONUS_KIND_BOMB}}

	unlocked, err := rpc_bonuses_unlocks.New(asked).Unlocked(t.Context(), cpsession.AccountID(ada))
	require.NoError(t, err)

	assert.Equal(t, []offers.Kind{"refill", "bomb"}, unlocked)
	assert.Equal(t, []string{ada.String()}, asked.asked)
}

func TestAKindThisBuildDoesNotKnowIsAnError(t *testing.T) {
	_, err := rpc_bonuses_unlocks.New(&bonuses{kinds: []planetv1.BonusKind{99}}).Unlocked(t.Context(), cpsession.AccountID{})

	require.ErrorIs(t, err, rpc_bonuses_unlocks.ErrUnknownKind)
}
