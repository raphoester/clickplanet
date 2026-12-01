package send_test_mail_usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys/usecases/draw_key_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/send_test_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpmail"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now      = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	operator = accounts.AccountID{15: 9}
)

type audience struct{}

func (audience) Members(context.Context, time.Time) (audiences.Members, error) {
	return audiences.Members{}, nil
}
func (audience) More() string { return "https://clickplanet.test/play?flags=mine" }

type noSale struct{}

func (noSale) Sale(context.Context) (*sales.Sale, error) { return nil, nil } //nolint:nilnil // none runs.

type ids struct{}

func (ids) NewMailID() mailings.MailID { return mailings.MailID{15: 1} }

type addressees map[accounts.AccountID]cpmail.Address

func (a addressees) Email(_ context.Context, account accounts.AccountID) (cpmail.Address, bool, error) {
	address, ok := a[account]
	return address, ok, nil
}

type mailer struct{ sent []cpmail.Mail }

func (m *mailer) Send(_ context.Context, mail cpmail.Mail) (cpmail.MessageID, error) {
	m.sent = append(m.sent, mail)
	return "sent", nil
}

func useCase(t *testing.T, sent *mailer, keyStore *keys.MemoryStore) send_test_mail_usecase.UseCase {
	t.Helper()
	clock := cptime.NewFixedClock(now)
	writer := write_mail_usecase.New(scenarios.NewMemoryStore(scenarios.TestFlagWaiting()),
		map[audiences.Name]audiences.Audience{audiences.FlagWaiting: audience{}}, noSale{},
		draw_key_usecase.New(keyStore, clock), ids{},
		mails.Links{Page: "https://clickplanet.test", OneClick: "https://api.clickplanet.test/promo/unsubscribe"}, clock)
	return send_test_mail_usecase.New(writer, addressees{operator: "operator@example.com"}, sent,
		cpmail.Named{Address: "news@clickplanet.test", Name: "ClickPlanet"}, "support@clickplanet.test")
}

func TestATestMailGoesToTheOperatorWithSamplesAndItsOwnKey(t *testing.T) {
	sent, keyStore := &mailer{}, keys.NewMemoryStore()

	out, err := useCase(t, sent, keyStore).Execute(t.Context(), send_test_mail_usecase.In{
		Mail:     write_mail_usecase.In{Scenario: "flag-waiting", Step: 2, Kind: scenarios.SaleSeveral},
		Operator: operator,
	})
	require.NoError(t, err)

	assert.Equal(t, cpmail.Address("operator@example.com"), out.To)
	assert.Equal(t, "Last day: −50% on your flags", out.Subject, "a sample sale while none runs")
	require.Len(t, sent.sent, 1)
	assert.Equal(t, cpmail.Named{Address: "news@clickplanet.test", Name: "ClickPlanet"}, sent.sent[0].From)
	assert.Contains(t, sent.sent[0].HTML, "France")
	assert.Contains(t, sent.sent[0].HTML, ">and 2 more<")
	key, drawn := keyStore.KeyOf(operator)
	require.True(t, drawn)
	assert.Contains(t, sent.sent[0].Headers["List-Unsubscribe"], string(key), "the operator's own way out")
}

func TestATestMailNeedsAnOperatorWithAnAddress(t *testing.T) {
	sent := &mailer{}
	in := write_mail_usecase.In{Scenario: "flag-waiting", Step: 1, Kind: scenarios.One}

	_, err := useCase(t, sent, keys.NewMemoryStore()).Execute(t.Context(), send_test_mail_usecase.In{Mail: in})
	require.ErrorIs(t, err, send_test_mail_usecase.ErrNoOperator)
	_, err = useCase(t, sent, keys.NewMemoryStore()).Execute(t.Context(),
		send_test_mail_usecase.In{Mail: in, Operator: accounts.AccountID{15: 8}})
	require.ErrorIs(t, err, send_test_mail_usecase.ErrNoAddress)
	assert.Empty(t, sent.sent)
}
