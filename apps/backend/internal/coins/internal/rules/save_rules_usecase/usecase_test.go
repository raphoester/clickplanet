package save_rules_usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rules/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func seeded() *coinsv1.Rules {
	rules := rates.Seeded()
	rules.Bonuses = offers.Seeded()
	return rules
}

func TestRulesThatPlayAreKept(t *testing.T) {
	rated, sold := rates.NewMemoryStore(rates.Rates{}), offers.NewMemoryStore(offers.Offers{})

	require.NoError(t, save_rules_usecase.New(cpatomic.FakeTransactioner{}, rated, sold).Execute(t.Context(), seeded()))

	kept, err := rated.Rates(t.Context())
	require.NoError(t, err)
	assert.Equal(t, rates.Rate{Coins: 15, Per: 1}, kept["answer_quizzes"])
	onSale, err := sold.Offers(t.Context())
	require.NoError(t, err)
	assert.Len(t, onSale, len(offers.Seeded()))
}

func TestRulesThatCannotPlayAreRefusedWithEveryReasonAndNothingIsKept(t *testing.T) {
	rated, sold := rates.NewMemoryStore(rates.Rates{}), offers.NewMemoryStore(offers.Offers{})
	broken := seeded()
	broken.Missions.BombIn.Per = proto.Uint32(0)
	broken.Bonuses[0].Price = 0

	err := save_rules_usecase.New(cpatomic.FakeTransactioner{}, rated, sold).Execute(t.Context(), broken)

	require.ErrorIs(t, err, rates.ErrInvalidRates)
	require.ErrorIs(t, err, offers.ErrInvalidOffers)
	kept, err := rated.Rates(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
	onSale, err := sold.Offers(t.Context())
	require.NoError(t, err)
	assert.Empty(t, onSale)
}
