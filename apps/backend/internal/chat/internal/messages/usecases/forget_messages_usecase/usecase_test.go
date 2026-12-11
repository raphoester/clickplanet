package forget_messages_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/inmemory_message_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages/usecases/forget_messages_usecase"
)

var (
	at  = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	ada = messages.AccountID{15: 1}
)

func TestAForgottenAccountsMessagesStayWithNoAccountOrAddress(t *testing.T) {
	sent := inmemory_message_storage.New()
	require.NoError(t, sent.Append(t.Context(), messages.NewRecord(messages.Restored(t, messages.Snapshot{
		ID: "hello", SentAt: at, Account: ada, Country: "fr", Text: "hello",
	}), "203.0.113.7", "agent")))

	require.NoError(t, forget_messages_usecase.New(sent).Execute(t.Context(), ada))

	kept := sent.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, messages.NoAccount, kept[0].Account)
	assert.Equal(t, "hello", kept[0].Text)
	_, err := sent.LatestAddress(t.Context(), ada)
	require.ErrorIs(t, err, messages.ErrNoAddress)
}
