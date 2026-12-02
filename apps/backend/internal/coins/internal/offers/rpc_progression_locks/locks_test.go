package rpc_progression_locks_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers/rpc_progression_locks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type progression struct {
	asked []string
	kinds []planetv1.BonusKind
}

func (p *progression) GetLockedKinds(
	_ context.Context, req *connect.Request[progressionv1.GetLockedKindsRequest],
) (*connect.Response[progressionv1.GetLockedKindsResponse], error) {
	p.asked = append(p.asked, req.Msg.GetAccountId())
	return connect.NewResponse(&progressionv1.GetLockedKindsResponse{Kinds: p.kinds}), nil
}

func TestTheKindsProgressionLocksAreReadInTheCoinsWords(t *testing.T) {
	ada := uuid.MustParse("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11")
	asked := &progression{kinds: []planetv1.BonusKind{planetv1.BonusKind_BONUS_KIND_MINE, planetv1.BonusKind_BONUS_KIND_RALLY}}

	locked, err := rpc_progression_locks.New(asked).Locked(t.Context(), cpsession.AccountID(ada))
	require.NoError(t, err)

	assert.Equal(t, []offers.Kind{"mine", "rally"}, locked)
	assert.Equal(t, []string{ada.String()}, asked.asked)
}

func TestAKindThisBuildDoesNotKnowIsAnError(t *testing.T) {
	_, err := rpc_progression_locks.New(&progression{kinds: []planetv1.BonusKind{99}}).Locked(t.Context(), cpsession.AccountID{})

	require.ErrorIs(t, err, rpc_progression_locks.ErrUnknownKind)
}
