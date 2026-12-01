package run_round_usecase_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/bounces"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/departures"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/draw_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/optouts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/rounds/usecases/run_round_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sequences"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	approved = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	ada      = run_round_usecase.AccountID{15: 1}
)

type audience struct{ members audiences.Members }

func (a *audience) Members(context.Context, time.Time) (audiences.Members, error) {
	members := audiences.Members{}
	for account, items := range a.members {
		members[account] = items
	}
	return members, nil
}

func (a *audience) More() string { return "https://clickplanet.test/play?flags=mine" }

type sale struct{ running *sales.Sale }

func (s *sale) Sale(context.Context) (*sales.Sale, error) { return s.running, nil }

type addressees struct {
	emails    map[run_round_usecase.AccountID]cpmail.Address
	languages map[run_round_usecase.AccountID]scenarios.Tag
}

func (a *addressees) Email(_ context.Context, account run_round_usecase.AccountID) (cpmail.Address, bool, error) {
	address, ok := a.emails[account]
	return address, ok, nil
}

func (a *addressees) Languages(
	context.Context, []run_round_usecase.AccountID,
) (map[run_round_usecase.AccountID]scenarios.Tag, error) {
	return a.languages, nil
}

type leavers struct{ asked []departures.AccountID }

func (l *leavers) Leaving(_ context.Context, accounts []departures.AccountID) ([]departures.AccountID, error) {
	var leaving []departures.AccountID
	for _, account := range accounts {
		for _, left := range l.asked {
			if left == account {
				leaving = append(leaving, account)
			}
		}
	}
	return leaving, nil
}

type mailer struct {
	sent   []cpmail.Mail
	answer error
}

func (m *mailer) Send(_ context.Context, mail cpmail.Mail) (cpmail.MessageID, error) {
	m.sent = append(m.sent, mail)
	if m.answer != nil {
		return "", m.answer
	}
	return "sent@cloudflare", nil
}

type ids struct{ drawn byte }

func (i *ids) NewSequenceID() sequences.SequenceID {
	i.drawn++
	return sequences.SequenceID{0: 0x5e, 15: i.drawn}
}

func (i *ids) NewMailID() mailings.MailID {
	i.drawn++
	return mailings.MailID{0: 0x3a, 15: i.drawn}
}

type round struct {
	clock      *cptime.FixedClock
	audience   *audience
	sale       *sale
	scenarios  *scenarios.MemoryStore
	sequences  *sequences.MemoryStore
	mailings   *mailings.MemoryStore
	bounces    *bounces.MemoryStore
	optOuts    *optouts.MemoryStore
	leavers    *leavers
	addressees *addressees
	keys       *keys.MemoryStore
	mailer     *mailer
	useCase    run_round_usecase.UseCase
}

// newRound is the first scenario, its audience naming ada's flag approved at 9:00, and ada's address.
func newRound(t *testing.T) *round {
	t.Helper()
	r := &round{
		clock:     cptime.NewFixedClock(approved.Add(2 * time.Hour)),
		audience:  &audience{members: audiences.Members{ada: {flag("s-1", approved)}}},
		sale:      &sale{},
		scenarios: scenarios.NewMemoryStore(scenarios.TestFlagWaiting()),
		sequences: sequences.NewMemoryStore(), mailings: mailings.NewMemoryStore(), bounces: bounces.NewMemoryStore(),
		optOuts: optouts.NewMemoryStore(), leavers: &leavers{}, keys: keys.NewMemoryStore(), mailer: &mailer{},
		addressees: &addressees{
			emails:    map[run_round_usecase.AccountID]cpmail.Address{ada: "ada@example.com"},
			languages: map[run_round_usecase.AccountID]scenarios.Tag{},
		},
	}
	r.useCase = run_round_usecase.New(run_round_usecase.Ports{
		Scenarios: r.scenarios, Audiences: map[audiences.Name]audiences.Audience{audiences.FlagWaiting: r.audience},
		Sale: r.sale, Sequences: r.sequences, Mailings: r.mailings, Bounces: r.bounces, OptOuts: r.optOuts,
		Leavers: r.leavers, Addressees: r.addressees, Keys: draw_key_usecase.New(r.keys, r.clock), Mailer: r.mailer,
	}, run_round_usecase.Letterhead{
		From:    cpmail.Named{Address: "news@clickplanet.test", Name: "ClickPlanet"},
		ReplyTo: "support@clickplanet.test",
		Links:   mails.Links{Page: "https://clickplanet.test", OneClick: "https://api.clickplanet.test/promo/unsubscribe"},
	}, cpatomic.FakeTransactioner{}, &ids{}, r.clock, slog.New(slog.DiscardHandler))
	return r
}

func flag(id string, joined time.Time) audiences.Item {
	return audiences.NewItem(audiences.ItemID(id), "Kurdistan", "https://media.test/"+id+".png",
		"https://clickplanet.test/play?submission="+id, joined)
}

func (r *round) run(t *testing.T) {
	t.Helper()
	require.NoError(t, r.useCase.Execute(t.Context()))
}

func TestAFlagApprovedIsMailedTwoHoursLaterFromNewsWithItsWayOut(t *testing.T) {
	r := newRound(t)

	r.run(t)

	require.Len(t, r.mailer.sent, 1)
	sent := r.mailer.sent[0]
	assert.Equal(t, cpmail.Named{Address: "news@clickplanet.test", Name: "ClickPlanet"}, sent.From)
	assert.Equal(t, cpmail.Address("ada@example.com"), sent.To)
	assert.Equal(t, cpmail.Address("support@clickplanet.test"), sent.ReplyTo)
	assert.Equal(t, "Kurdistan is waiting!", sent.Subject)
	key, drawn := r.keys.KeyOf(ada)
	require.True(t, drawn, "the first mail draws the account's key")
	assert.Equal(t, "<https://api.clickplanet.test/promo/unsubscribe?k="+string(key)+">", sent.Headers["List-Unsubscribe"])
	assert.Equal(t, "List-Unsubscribe=One-Click", sent.Headers["List-Unsubscribe-Post"])

	kept := r.mailings.Kept()
	require.Len(t, kept, 1)
	assert.Equal(t, mailings.Sent, kept[0].Outcome)
	assert.Equal(t, scenarios.One, kept[0].Kind)
	assert.Equal(t, scenarios.English, kept[0].Language)
	assert.Equal(t, []mailings.Item{{ID: "s-1", Name: "Kurdistan"}}, kept[0].Items)
	assert.Contains(t, sent.HTML, "m="+kept[0].ID.String(), "its links carry its id")

	running := r.sequences.Kept()
	require.Len(t, running, 1)
	assert.Equal(t, 1, running[0].Step, "it waits on the second step")
	assert.Equal(t, r.clock.Now(), running[0].WaitsFrom, "from this mail")
}

func TestASecondRoundSendsNothingAgain(t *testing.T) {
	r := newRound(t)
	r.run(t)

	r.clock.Advance(10 * time.Minute)
	r.run(t)

	assert.Len(t, r.mailer.sent, 1)
}

func TestTheSecondStepIsALastCallThreeDaysLaterThenTheSequenceFinishes(t *testing.T) {
	r := newRound(t)
	r.run(t)

	r.clock.Advance(3 * 24 * time.Hour)
	r.run(t)

	require.Len(t, r.mailer.sent, 2)
	assert.Equal(t, "Claim Kurdistan before someone else does", r.mailer.sent[1].Subject)
	assert.Equal(t, sequences.Finished, r.sequences.Kept()[0].Ended)
}

func TestASaleRunningSendsTheSaleVersion(t *testing.T) {
	r := newRound(t)
	running := sales.New(50, r.clock.Now().Add(3*24*time.Hour), sales.Plan{Period: "week", Amount: 400, Currency: "eur"})
	r.sale.running = &running

	r.run(t)

	require.Len(t, r.mailer.sent, 1)
	assert.Equal(t, "−50% on Kurdistan", r.mailer.sent[0].Subject)
	assert.Contains(t, r.mailer.sent[0].HTML, "The sale ends in 3 days.")
	assert.Equal(t, scenarios.SaleOne, r.mailings.Kept()[0].Kind)
}

func TestAMailGoesInThePlayersLanguageWhenTheScenarioHasWordsInIt(t *testing.T) {
	r := newRound(t)
	french := scenarios.TestFlagWaiting()
	words := french.Steps[0].Words[scenarios.English]
	words.One.Subject = "{flag} vous attend !"
	french.Steps[0].Words["fr"] = words
	r.scenarios = scenarios.NewMemoryStore(french)
	r.useCase = newRoundWith(t, r)
	r.addressees.languages[ada] = "fr"

	r.run(t)

	require.Len(t, r.mailer.sent, 1)
	assert.Equal(t, "Kurdistan vous attend !", r.mailer.sent[0].Subject)
	assert.Equal(t, scenarios.Tag("fr"), r.mailings.Kept()[0].Language)

	r.addressees.languages[ada] = "ja"
	r.clock.Advance(3 * 24 * time.Hour)
	r.run(t)
	require.Len(t, r.mailer.sent, 2)
	assert.Equal(t, scenarios.English, r.mailings.Kept()[1].Language, "no words in Japanese: English")
}

func TestABounceIsKeptAndTheAddressGetsNoMarketingMailAgain(t *testing.T) {
	r := newRound(t)
	r.mailer.answer = cpmail.ErrBounced

	r.run(t)

	assert.Equal(t, mailings.Bounced, r.mailings.Kept()[0].Outcome)
	assert.Equal(t, sequences.Bounced, r.sequences.Kept()[0].Ended)
	bounced, err := r.bounces.Bounced(t.Context(), "ADA@example.com")
	require.NoError(t, err)
	assert.True(t, bounced)

	// A new flag, a week later: it enters again, and ends at once with no mail.
	r.mailer.answer = nil
	r.clock.Advance(8 * 24 * time.Hour)
	r.audience.members[ada] = []audiences.Item{flag("s-2", r.clock.Now().Add(-3*time.Hour))}
	r.run(t)
	assert.Len(t, r.mailer.sent, 1)
	ended := r.sequences.Kept()
	require.Len(t, ended, 2)
	assert.Equal(t, sequences.Bounced, ended[1].Ended)
}

func TestASendThatFailsIsKeptFailedAndNeverSentAgain(t *testing.T) {
	r := newRound(t)
	r.mailer.answer = assert.AnError

	require.ErrorIs(t, r.useCase.Execute(t.Context()), assert.AnError)

	assert.Equal(t, mailings.Failed, r.mailings.Kept()[0].Outcome)
	r.mailer.answer = nil
	r.clock.Advance(time.Hour)
	r.run(t)
	assert.Len(t, r.mailer.sent, 1, "it may have gone")
}

func TestAMailKeptBeforeACrashIsLostAndNotSentTwice(t *testing.T) {
	r := newRound(t)
	r.run(t)
	sequence := r.sequences.Kept()[0]
	// A crash after the keep left the sequence on its first step: the next round finds its mail kept.
	waiting, err := sequences.Snapshot{
		ID: sequence.ID, Account: ada, Scenario: sequence.Scenario, StartedAt: sequence.StartedAt,
		EnteredAt: sequence.EnteredAt, WaitsFrom: sequence.StartedAt,
	}.Restore()
	require.NoError(t, err)
	require.NoError(t, r.sequences.Save(t.Context(), waiting))

	r.run(t)
	assert.Equal(t, 0, r.sequences.Kept()[0].Step, "the mail kept counts in the cap")

	r.clock.Advance(25 * time.Hour)
	r.run(t)
	assert.Len(t, r.mailer.sent, 1)
	assert.Equal(t, 1, r.sequences.Kept()[0].Step, "moved on past the step it kept")
}

func TestAnAccountWithNoAddressSkipsTheStep(t *testing.T) {
	r := newRound(t)
	delete(r.addressees.emails, ada)

	r.run(t)

	assert.Empty(t, r.mailer.sent)
	assert.Empty(t, r.mailings.Kept())
	assert.Equal(t, 1, r.sequences.Kept()[0].Step)
}

func TestAnAccountPlayerSaysIsLeavingGetsNoMail(t *testing.T) {
	r := newRound(t)
	r.leavers.asked = []departures.AccountID{ada}

	r.run(t)

	assert.Empty(t, r.mailer.sent, "asked deleted before promo heard player's streams")
	assert.Equal(t, sequences.Leaving, r.sequences.Kept()[0].Ended)
}

func TestAnAccountThatSaidNoGetsNoMail(t *testing.T) {
	r := newRound(t)
	require.NoError(t, r.optOuts.Keep(t.Context(), ada, approved))

	r.run(t)

	assert.Empty(t, r.mailer.sent)
	assert.Equal(t, sequences.OptedOut, r.sequences.Kept()[0].Ended)
}

func newRoundWith(t *testing.T, r *round) run_round_usecase.UseCase {
	t.Helper()
	return run_round_usecase.New(run_round_usecase.Ports{
		Scenarios: r.scenarios, Audiences: map[audiences.Name]audiences.Audience{audiences.FlagWaiting: r.audience},
		Sale: r.sale, Sequences: r.sequences, Mailings: r.mailings, Bounces: r.bounces, OptOuts: r.optOuts,
		Leavers: r.leavers, Addressees: r.addressees, Keys: draw_key_usecase.New(r.keys, r.clock), Mailer: r.mailer,
	}, run_round_usecase.Letterhead{
		From:    cpmail.Named{Address: "news@clickplanet.test", Name: "ClickPlanet"},
		ReplyTo: "support@clickplanet.test",
		Links:   mails.Links{Page: "https://clickplanet.test", OneClick: "https://api.clickplanet.test/promo/unsubscribe"},
	}, cpatomic.FakeTransactioner{}, &ids{}, r.clock, slog.New(slog.DiscardHandler))
}
