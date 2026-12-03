package save_rules_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	coinsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/coins/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rules/save_rules_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
)

func handler(store *rates.MemoryStore) save_rules_handler.SaveRulesHandler {
	return save_rules_handler.New(save_rules_usecase.New(cpatomic.FakeTransactioner{}, store, offers.NewMemoryStore(offers.Offers{}), &flagtime.FixedSale{}))
}

func TestRatesThatPlayAreSaved(t *testing.T) {
	store := rates.NewMemoryStore(rates.Rates{})

	_, err := handler(store).SaveRules(t.Context(),
		connect.NewRequest(&coinsv1.SaveRulesRequest{Rules: rates.Seeded()}))
	require.NoError(t, err)

	kept, err := store.Rates(t.Context())
	require.NoError(t, err)
	assert.Len(t, kept, 9)
}

func TestRatesThatCannotPlayAreAnInvalidArgument(t *testing.T) {
	broken := rates.Seeded()
	broken.Missions.TakeFor.Per = proto.Uint32(0)

	_, err := handler(rates.NewMemoryStore(rates.Rates{})).SaveRules(t.Context(),
		connect.NewRequest(&coinsv1.SaveRulesRequest{Rules: broken}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Contains(t, err.Error(), "missions.take_for.per is 0")
}

func TestOffersThatCannotBeSoldAreAnInvalidArgument(t *testing.T) {
	broken := rates.Seeded()
	broken.Bonuses = []*coinsv1.BonusOffer{{Quantity: 1, Price: 5}}

	_, err := handler(rates.NewMemoryStore(rates.Rates{})).SaveRules(t.Context(), connect.NewRequest(&coinsv1.SaveRulesRequest{Rules: broken}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
