package mails_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

var (
	now   = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	links = mails.Links{Page: "https://clickplanet.test", OneClick: "https://api.clickplanet.test/promo/unsubscribe"}
	mail  = mailings.MailID{0: 0x12, 15: 0x34}
	key   = keys.Key("0123456789abcdef0123456789abcdef")
)

func flag(id, name string) audiences.Item {
	return audiences.NewItem(audiences.ItemID(id), name, "https://media.test/"+id+".png",
		"https://clickplanet.test/play?submission="+id, now)
}

func words(t *testing.T, step int, kind scenarios.Kind) scenarios.Version {
	t.Helper()
	version, _, err := scenarios.Restored(scenarios.TestFlagWaiting()).Words(step, kind, scenarios.English)
	require.NoError(t, err)
	return version
}

func TestOneFlagIsTheBigCardItsLinkCarryingTheMail(t *testing.T) {
	composed, err := links.Compose(mails.Letter{
		Words: words(t, 0, scenarios.One), Kind: scenarios.One, Items: []audiences.Item{flag("s-1", "Kurdistan")},
		More: "https://clickplanet.test/play?flags=mine", Mail: mail, Key: key, Now: now,
	})
	require.NoError(t, err)

	assert.Equal(t, "Kurdistan is waiting!", composed.Subject, "no \"the\" before a name")
	for _, said := range []string{
		"Kurdistan is waiting!", "Approved. Pay and it goes on the map at its capital.", "Open my flag",
		"Until it&#39;s paid, another player can take the name.",
		`href="https://clickplanet.test/play?m=` + mail.String() + `&amp;submission=s-1"`,
		`src="https://media.test/s-1.png"`,
		`href="https://clickplanet.test/emails?k=` + string(key) + `"`, ">Unsubscribe<",
	} {
		assert.Contains(t, composed.HTML, said)
	}
	assert.Contains(t, composed.Text, "https://clickplanet.test/play?m="+mail.String()+"&submission=s-1")
	assert.Contains(t, composed.Text, "https://clickplanet.test/emails?k="+string(key))
	assert.Equal(t, map[string]string{
		"List-Unsubscribe":      "<https://api.clickplanet.test/promo/unsubscribe?k=" + string(key) + ">",
		"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
	}, composed.Headers)
}

func TestSeveralFlagsAreARowEachFiveAtMostThenTheRestLinked(t *testing.T) {
	items := make([]audiences.Item, 0, 7)
	for i := range 7 {
		items = append(items, flag(fmt.Sprintf("s-%d", i), fmt.Sprintf("Flag %d", i)))
	}
	composed, err := links.Compose(mails.Letter{
		Words: words(t, 0, scenarios.Several), Kind: scenarios.Several, Items: items,
		More: "https://clickplanet.test/play?flags=mine", Mail: mail, Key: key, Now: now,
	})
	require.NoError(t, err)

	assert.Equal(t, "Your flags are waiting!", composed.Subject)
	assert.Contains(t, composed.HTML, "Flag 4")
	assert.NotContains(t, composed.HTML, "Flag 5", "five rows at most")
	assert.Contains(t, composed.HTML, ">and 2 more<")
	assert.Contains(t, composed.HTML, `href="https://clickplanet.test/play?flags=mine&amp;m=`+mail.String()+`"`)
	assert.Equal(t, 5, strings.Count(composed.HTML, ">Open<"), "Open on each row")
}

func TestASaleMailWearsTheSalesLookAndTellsItsEnd(t *testing.T) {
	sale := sales.New(50, now.Add(5*time.Hour+30*time.Minute), sales.Plan{Period: "week", Amount: 400, Currency: "eur"})
	composed, err := links.Compose(mails.Letter{
		Words: words(t, 1, scenarios.SaleOne), Kind: scenarios.SaleOne, Items: []audiences.Item{flag("s-1", "Kurdistan")},
		More: "https://clickplanet.test/play?flags=mine", Sale: &sale, Mail: mail, Key: key, Now: now,
	})
	require.NoError(t, err)

	assert.Equal(t, "Last day: −50% on Kurdistan", composed.Subject)
	for _, said := range []string{"The sale ends in 5 hours.", "−50%", "€4.00", "€2.00", "Ends in 5 hours"} {
		assert.Contains(t, composed.HTML, said)
	}
}
