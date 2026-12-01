package save_rates_usecase_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates"
	"github.com/raphoester/clickplanet.lol-backend/internal/coins/internal/rates/usecases/save_rates_usecase"
)

func TestRatesThatPlayAreKept(t *testing.T) {
	store := rates.NewMemoryStore(rates.Rates{})

	require.NoError(t, save_rates_usecase.New(store).Execute(t.Context(), rates.Seeded()))

	kept, err := store.Rates(t.Context())
	require.NoError(t, err)
	assert.Equal(t, rates.Rate{Coins: 15, Per: 1}, kept["answer_quizzes"])
}

func TestRatesThatCannotPlayAreRefusedAndNothingIsKept(t *testing.T) {
	store := rates.NewMemoryStore(rates.Rates{})
	broken := rates.Seeded()
	broken.Missions.BombIn.Per = proto.Uint32(0)

	err := save_rates_usecase.New(store).Execute(t.Context(), broken)

	require.ErrorIs(t, err, rates.ErrInvalidRates)
	kept, err := store.Rates(t.Context())
	require.NoError(t, err)
	assert.Empty(t, kept)
}
