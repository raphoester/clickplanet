package offers_query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/coinsv1controller/get_offers_handler/offers_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/flagtime"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/offers"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheOffersAreTheDocumentsInItsOrder(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "coins", migrations.FS)

	answer, err := offers_query.NewPostgresQuery(db).Offers(t.Context())
	require.NoError(t, err)

	require.Len(t, answer.GetOffers(), len(offers.Seeded()))
	for i, offer := range answer.GetOffers() {
		assert.True(t, proto.Equal(offers.Seeded()[i], offer), "%v", offer)
	}
	assert.True(t, proto.Equal(flagtime.Seeded(), answer.GetFlagTime()), "%v", answer.GetFlagTime())
}
