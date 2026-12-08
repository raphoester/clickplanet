package stop_emails_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/usecases/set_emails_by_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/stop_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ada = keys.AccountID{15: 1}

const adas = "0123456789abcdef0123456789abcdef"

func handler() (stop_emails_handler.StopEmailsHandler, *optouts.MemoryStore) {
	held, out := keys.NewMemoryStore(), optouts.NewMemoryStore()
	held.Keep(ada, adas)
	useCase := set_emails_by_key_usecase.New(held, out, cptime.NewFixedClock(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)))
	return stop_emails_handler.New(useCase), out
}

func TestAKeyStopsItsAccountsMailsWithNoToken(t *testing.T) {
	h, out := handler()

	_, err := h.StopEmails(t.Context(), connect.NewRequest(&promov1.StopEmailsRequest{Key: adas}))

	require.NoError(t, err)
	_, stopped := out.Out(ada)
	assert.True(t, stopped)
}

func TestAKeyNoAccountHoldsIsNotFound(t *testing.T) {
	h, _ := handler()

	_, err := h.StopEmails(t.Context(), connect.NewRequest(&promov1.StopEmailsRequest{Key: "ffffffffffffffffffffffffffffffff"}))

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
}

func TestWhatIsNotAKeysShapeIsInvalidArgument(t *testing.T) {
	h, _ := handler()

	_, err := h.StopEmails(t.Context(), connect.NewRequest(&promov1.StopEmailsRequest{Key: "<script>"}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
