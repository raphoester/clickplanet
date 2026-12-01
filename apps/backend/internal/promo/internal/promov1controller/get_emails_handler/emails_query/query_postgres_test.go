package emails_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts/postgres_optout_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/get_emails_handler/emails_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestAnAccountIsInUntilItSaysNoAndAgainOnceItSaysYes(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	query, store := emails_query.NewPostgresQuery(db), postgres_optout_store.New(db)
	ada, bob := accounts.AccountID(uuid.New()), accounts.AccountID(uuid.New())

	on, err := query.EmailsOn(t.Context(), ada)
	require.NoError(t, err)
	assert.True(t, on, "no row means in, an account from before the opt-out too")

	require.NoError(t, store.Keep(t.Context(), ada, time.Now()))
	on, err = query.EmailsOn(t.Context(), ada)
	require.NoError(t, err)
	assert.False(t, on)
	on, err = query.EmailsOn(t.Context(), bob)
	require.NoError(t, err)
	assert.True(t, on, "another account's no is not this one's")

	require.NoError(t, store.Forget(t.Context(), ada))
	on, err = query.EmailsOn(t.Context(), ada)
	require.NoError(t, err)
	assert.True(t, on)
}
