package write_mail_usecase_test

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
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails/usecases/write_mail_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ada = accounts.AccountID{15: 1}
)

type audience struct{}

func (audience) Members(context.Context, time.Time) (audiences.Members, error) {
	return audiences.Members{ada: {
		audiences.NewItem("s-2", "Kurdistan", "https://media.test/2.png", "https://clickplanet.test/play?submission=s-2", now),
		audiences.NewItem("s-1", "Rennes", "https://media.test/1.png", "https://clickplanet.test/play?submission=s-1", now),
	}}, nil
}

func (audience) More() string { return "https://clickplanet.test/play?flags=mine" }

type sale struct{ running *sales.Sale }

func (s sale) Sale(context.Context) (*sales.Sale, error) { return s.running, nil }

type ids struct{}

func (ids) NewMailID() mailings.MailID { return mailings.MailID{15: 1} }

func writer(running *sales.Sale, keyStore *keys.MemoryStore) write_mail_usecase.UseCase {
	clock := cptime.NewFixedClock(now)
	return write_mail_usecase.New(scenarios.NewMemoryStore(scenarios.TestFlagWaiting()),
		map[audiences.Name]audiences.Audience{audiences.FlagWaiting: audience{}}, sale{running: running},
		draw_key_usecase.New(keyStore, clock), ids{},
		mails.Links{Page: "https://clickplanet.test", OneClick: "https://api.clickplanet.test/promo/unsubscribe"}, clock)
}

func TestAPreviewIsAPlayersItemsAsTheyAreNow(t *testing.T) {
	keyStore := keys.NewMemoryStore()

	written, err := writer(nil, keyStore).Write(t.Context(), write_mail_usecase.In{
		Scenario: "flag-waiting", Step: 1, Kind: scenarios.Several, Account: &ada,
	})
	require.NoError(t, err)

	assert.Equal(t, "Your flags are waiting!", written.Subject)
	assert.Contains(t, written.HTML, "Kurdistan")
	assert.Contains(t, written.HTML, "Rennes")
	assert.Equal(t, scenarios.English, written.Language)
	key, drawn := keyStore.KeyOf(ada)
	require.True(t, drawn, "the player's key is drawn if it has none")
	assert.Contains(t, written.Text, "/emails?k="+string(key))
}

func TestAPreviewWithNoPlayerIsSamplesAndTheRunningSale(t *testing.T) {
	running := sales.New(30, now.Add(5*time.Hour))

	written, err := writer(&running, keys.NewMemoryStore()).Write(t.Context(), write_mail_usecase.In{
		Scenario: "flag-waiting", Step: 1, Kind: scenarios.SaleOne, Language: "fr",
	})
	require.NoError(t, err)

	assert.Equal(t, "−30% on France", written.Subject)
	assert.Equal(t, scenarios.English, written.Language, "no words in French: English, as a player would read")
	assert.Contains(t, written.HTML, "https://clickplanet.test/static/countries/png100px/fr.png")
	assert.Contains(t, written.Text, "/emails?k=00000000000000000000000000000000", "a key nobody holds")
}

func TestAPreviewIsRefusedWhatItCannotWrite(t *testing.T) {
	bob := accounts.AccountID{15: 2}
	for name, in := range map[string]write_mail_usecase.In{
		"no scenario":        {Scenario: "flag-paid", Step: 1, Kind: scenarios.One},
		"no step":            {Scenario: "flag-waiting", Step: 3, Kind: scenarios.One},
		"no version":         {Scenario: "flag-waiting", Step: 1, Kind: "two"},
		"a player not named": {Scenario: "flag-waiting", Step: 1, Kind: scenarios.One, Account: &bob},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := writer(nil, keys.NewMemoryStore()).Write(t.Context(), in)
			assert.Error(t, err)
		})
	}
	_, err := writer(nil, keys.NewMemoryStore()).Write(t.Context(),
		write_mail_usecase.In{Scenario: "flag-waiting", Step: 1, Kind: scenarios.One, Account: &bob})
	assert.ErrorIs(t, err, write_mail_usecase.ErrNotInAudience)
}
