package resume_emails_handler_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/resume_emails_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var ada = keys.AccountID{15: 1}

const adas = "0123456789abcdef0123456789abcdef"

func handler(t *testing.T) (resume_emails_handler.ResumeEmailsHandler, *optouts.MemoryStore) {
	t.Helper()
	held, out := keys.NewMemoryStore(), optouts.NewMemoryStore()
	held.Keep(ada, adas)
	require.NoError(t, out.Keep(t.Context(), ada, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)))
	useCase := set_emails_by_key_usecase.New(held, out, cptime.NewFixedClock(time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)))
	return resume_emails_handler.New(useCase), out
}

func TestAKeyTurnsItsAccountsMailsBackOnWithNoToken(t *testing.T) {
	h, out := handler(t)

	_, err := h.ResumeEmails(t.Context(), connect.NewRequest(&promov1.ResumeEmailsRequest{Key: adas}))

	require.NoError(t, err)
	_, stopped := out.Out(ada)
	assert.False(t, stopped)
}

func TestAKeyNoAccountHoldsIsNotFound(t *testing.T) {
	h, out := handler(t)

	_, err := h.ResumeEmails(t.Context(), connect.NewRequest(&promov1.ResumeEmailsRequest{Key: "ffffffffffffffffffffffffffffffff"}))

	assert.Equal(t, connect.CodeNotFound, connect.CodeOf(err))
	_, stopped := out.Out(ada)
	assert.True(t, stopped)
}

func TestWhatIsNotAKeysShapeIsInvalidArgument(t *testing.T) {
	h, _ := handler(t)

	_, err := h.ResumeEmails(t.Context(), connect.NewRequest(&promov1.ResumeEmailsRequest{}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
