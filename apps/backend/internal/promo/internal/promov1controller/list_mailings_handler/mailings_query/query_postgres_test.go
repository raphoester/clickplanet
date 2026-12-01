package mailings_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings/postgres_mailing_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/promov1controller/list_mailings_handler/mailings_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences/postgres_sequence_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var noon = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func TestTheOperatorReadsEachMailSinceAMomentTheNewestFirstWithWhatCameOfIt(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "promo", migrations.FS)
	store, running := postgres_mailing_store.New(db), postgres_sequence_store.New(db)
	ada := mailings.AccountID{15: 1}
	outcomes := []mailings.Outcome{mailings.Sent, mailings.Failed, mailings.Bounced, mailings.Kept}
	for i, kind := range scenarios.Kinds() {
		sequence := sequences.Start(sequences.SequenceID{15: byte(i + 1)}, ada, "flag-waiting", noon, noon)
		require.NoError(t, running.Save(t.Context(), sequence.Closed(sequences.Finished, noon)))
		if i%2 == 1 {
			sequence = sequence.Moved(noon, 2)
		}
		id := mailings.MailID{15: byte(i + 1)}
		_, err := store.Keep(t.Context(), mailings.New(id, sequence, kind, "fr", []audiences.Item{
			audiences.NewItem("s-2", "Kurdistan", "", "", noon), audiences.NewItem("s-1", "Rennes", "", "", noon),
		}, noon.Add(time.Duration(i)*time.Hour)))
		require.NoError(t, err)
		require.NoError(t, store.Settle(t.Context(), id, outcomes[i]))
	}
	require.NoError(t, store.Click(t.Context(), mailings.MailID{15: 4}, noon.Add(4*time.Hour)))
	require.NoError(t, store.Click(t.Context(), mailings.MailID{15: 4}, noon.Add(5*time.Hour)))

	read, err := mailings_query.NewPostgresQuery(db).Mailings(t.Context(), noon.Add(time.Hour))
	require.NoError(t, err)

	require.Len(t, read.GetMailings(), 3, "the one kept before the moment is left out")
	latest := read.GetMailings()[0]
	assert.Equal(t, mailings.MailID{15: 4}.String(), latest.GetId())
	assert.Equal(t, ada.String(), latest.GetAccountId())
	assert.Equal(t, "flag-waiting", latest.GetScenario())
	assert.Equal(t, uint32(2), latest.GetStep(), "1 for the first")
	assert.Equal(t, "fr", latest.GetLanguage())
	assert.Equal(t, promov1.MailOutcome_MAIL_OUTCOME_KEPT, latest.GetOutcome())
	assert.True(t, latest.GetClickedAt().AsTime().Equal(noon.Add(4*time.Hour)), "its first click")
	assert.Equal(t, []string{"Kurdistan", "Rennes"}, []string{latest.GetItems()[0].GetName(), latest.GetItems()[1].GetName()})
	assert.Equal(t, "s-2", latest.GetItems()[0].GetId())
	assert.Nil(t, read.GetMailings()[1].GetClickedAt())

	every, err := mailings_query.NewPostgresQuery(db).Mailings(t.Context(), noon)
	require.NoError(t, err)
	for i, mailing := range every.GetMailings() {
		kind, ok := scenariomessage.KindOf(mailing.GetVersion())
		require.True(t, ok, "every version the round keeps reads back")
		assert.Equal(t, scenarios.Kinds()[len(scenarios.Kinds())-1-i], kind)
	}
	assert.Equal(t, []promov1.MailOutcome{
		promov1.MailOutcome_MAIL_OUTCOME_KEPT, promov1.MailOutcome_MAIL_OUTCOME_BOUNCED,
		promov1.MailOutcome_MAIL_OUTCOME_FAILED, promov1.MailOutcome_MAIL_OUTCOME_SENT,
	}, []promov1.MailOutcome{
		every.GetMailings()[0].GetOutcome(), every.GetMailings()[1].GetOutcome(), every.GetMailings()[2].GetOutcome(),
		every.GetMailings()[3].GetOutcome(),
	}, "every outcome the round keeps reads back")
}
