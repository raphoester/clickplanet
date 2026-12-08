package guest_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/guests/internal/guest"
)

func TestANewGuestIsNamedGuestAndFourDigits(t *testing.T) {
	arrival, err := guest.NewArrival(time.Now())
	require.NoError(t, err)

	assert.Regexp(t, `^Guest [1-9][0-9]{3}$`, string(arrival.Guest.Name))
	assert.Len(t, string(arrival.Token), 64)
}

func TestTwoGuestsGetTwoTokens(t *testing.T) {
	first, err := guest.NewArrival(time.Now())
	require.NoError(t, err)
	second, err := guest.NewArrival(time.Now())
	require.NoError(t, err)

	assert.NotEqual(t, first.Token, second.Token)
	assert.NotEqual(t, first.Token.Hash(), second.Token.Hash())
	assert.NotEqual(t, first.Guest.ID, second.Guest.ID)
}

func TestTheNameAGuestIsGivenIsOneItCouldPick(t *testing.T) {
	for range 50 {
		arrival, err := guest.NewArrival(time.Now())
		require.NoError(t, err)

		_, err = guest.NameOf(string(arrival.Guest.Name))
		require.NoError(t, err, "the lobby shows it in the name field")
	}
}
