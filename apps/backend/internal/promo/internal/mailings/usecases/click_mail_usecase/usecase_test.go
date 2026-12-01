package click_mail_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/usecases/click_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

func TestTheFirstClickIsKeptOnceAndAnUnknownMailKeepsNothing(t *testing.T) {
	sentAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	store := mailings.NewMemoryStore()
	sequence := sequences.Start(sequences.SequenceID{15: 1}, mailings.AccountID{15: 1}, "flag-waiting", sentAt, sentAt)
	_, err := store.Keep(t.Context(), mailings.New(mailings.MailID{15: 1}, sequence, scenarios.One, scenarios.English,
		nil, sentAt))
	require.NoError(t, err)
	clock := cptime.NewFixedClock(sentAt.Add(time.Hour))
	click := click_mail_usecase.New(store, clock)

	require.NoError(t, click.Execute(t.Context(), mailings.MailID{15: 1}))
	clock.Advance(time.Hour)
	require.NoError(t, click.Execute(t.Context(), mailings.MailID{15: 1}), "the page told twice")
	require.NoError(t, click.Execute(t.Context(), mailings.MailID{15: 2}), "a test mail's link")

	kept := store.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, sentAt.Add(time.Hour), kept[0].ClickedAt)
}
