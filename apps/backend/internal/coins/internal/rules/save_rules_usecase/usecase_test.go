package save_rules_usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rules/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func seeded() *coinsv1.Rules {
	rules := rates.Seeded()
	rules.Bonuses = offers.Seeded()
	rules.FlagTime = flagtime.Seeded()
	return rules
}

func TestRulesThatPlayAreKept(t *testing.T) {
	rated, sold, sale := rates.NewMemoryStore(rates.Rates{}), offers.NewMemoryStore(offers.Offers{}), &flagtime.FixedSale{}

	require.NoError(t, save_rules_usecase.New(cpatomic.FakeTransactioner{}, rated, sold, sale).Execute(t.Context(), seeded()))

	kept, err := rated.Rates(t.Context())
	require.NoError(t, err)
	assert.Equal(t, rates.Rate{Coins: 15, Per: 1}, kept["answer_quizzes"])
	onSale, err := sold.Offers(t.Context())
	require.NoError(t, err)
	assert.Len(t, onSale, len(offers.Seeded()))
	assert.Equal(t, uint32(7), sale.Kept.DaysPlayed)
	assert.Len(t, sale.Kept.Offers, 3)
}

func TestRulesThatCannotPlayAreRefusedWithEveryReasonAndNothingIsKept(t *testing.T) {
	rated, sold, sale := rates.NewMemoryStore(rates.Rates{}), offers.NewMemoryStore(offers.Offers{}), &flagtime.FixedSale{}
	broken := seeded()
	broken.Missions.BombIn.Per = proto.Uint32(0)
	broken.Bonuses[0].Price = 0
	broken.FlagTime.Offers[1].Price = 0

	err := save_rules_usecase.New(cpatomic.FakeTransactioner{}, rated, sold, sale).Execute(t.Context(), broken)

	require.ErrorIs(t, err, rates.ErrInvalidRates)
	require.ErrorIs(t, err, offers.ErrInvalidOffers)
	require.ErrorIs(t, err, flagtime.ErrInvalidSale)
	assert.Empty(t, sale.Kept.Offers)
	kept, err := rated.Rates(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
	onSale, err := sold.Offers(t.Context())
	require.NoError(t, err)
	assert.Empty(t, onSale)
}
