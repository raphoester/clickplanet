package scenarios_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
)

var monday = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)

func TestTheFirstScenarioIsTaken(t *testing.T) {
	assert.Empty(t, scenarios.TestFlagWaiting().Refusals())
}

func TestEveryRefusalIsNamedAtOnce(t *testing.T) {
	broken := scenarios.TestFlagWaiting()
	broken.Name, broken.Audience, broken.ReenterAfter = "Flag Waiting", "flags-paid", -time.Hour
	first := broken.Steps[0].Words[scenarios.English]
	first.One.Subject = "{flags.more} more for {player}"
	first.Several.Subject = "{flag} waits\nBcc: everyone"
	first.Several.More = ""
	first.SaleOne.Line = "Only {sale.percent% off"
	first.One.More = "and more"
	first.SaleSeveral.Button = strings.Repeat("x", 31)
	broken.Steps[0].Words = map[scenarios.Tag]scenarios.WordsSnapshot{"fr": first, "pt_BR": first}
	broken.Steps[1].Wait = 100 * 24 * time.Hour

	_, err := broken.Restore()
	require.ErrorIs(t, err, scenarios.ErrInvalidScenario)
	for _, reason := range []string{
		`the name "Flag Waiting"`,
		`no audience of that name: "flags-paid"`,
		"reenterAfter -1h0m0s",
		"step 1: no words in English",
		`step 1: "pt_BR" is not a language tag`,
		"step 1 fr one subject: {flags.more} is not filled",
		"step 1 fr one subject: {player} is not filled",
		"step 1 fr several subject: {flag} is not filled",
		"step 1 fr several subject: a subject is one line",
		"step 1 fr several more: 0 characters",
		"step 1 fr saleOne line: a brace opens or closes no placeholder",
		"step 1 fr one more: a version of one item lists every item",
		"step 1 fr saleSeveral button: 31 characters",
		"step 2: a wait of 2400h0m0s",
	} {
		assert.ErrorContains(t, err, reason)
	}
	assert.NotContains(t, err.Error(), "step 2 en", "the words the rules take are not refused")
}

func TestASaleVersionFillsTheSaleAndAOneVersionTheFlag(t *testing.T) {
	broken := scenarios.TestFlagWaiting()
	words := broken.Steps[0].Words[scenarios.English]
	words.One.Line = "{sale.percent}% off"
	broken.Steps[0].Words[scenarios.English] = words

	assert.Equal(t, []string{
		"step 1 en one line: {sale.percent} is not filled in a one version's line, which fills {flags.count}, {flag}",
	}, broken.Refusals())
}

func TestAStepIsDueAfterItsWait(t *testing.T) {
	scenario := scenarios.Restored(scenarios.TestFlagWaiting())

	at, lastCall, err := scenario.Due(0, monday, nil)
	require.NoError(t, err)
	assert.Equal(t, monday.Add(2*time.Hour), at)
	assert.False(t, lastCall)

	_, _, err = scenario.Due(2, monday, nil)
	require.ErrorIs(t, err, scenarios.ErrUnknownStep)
}

// The second step waits 3 days from the first mail, and is a last call.
func TestALastCallGoesOnARunningSalesLastDay(t *testing.T) {
	scenario := scenarios.Restored(scenarios.TestFlagWaiting())
	ends := func(in time.Duration) *time.Time {
		at := monday.Add(in)
		return &at
	}
	for name, sale := range map[string]struct {
		ends     *time.Time
		due      time.Time
		lastCall bool
	}{
		"no sale: its wait":                                  {ends: nil, due: monday.Add(72 * time.Hour)},
		"it would fall after the sale: earlier":              {ends: ends(36 * time.Hour), due: monday.Add(12 * time.Hour), lastCall: true},
		"it would fall before the sale's last day: later":    {ends: ends(10 * 24 * time.Hour), due: monday.Add(9 * 24 * time.Hour), lastCall: true},
		"it falls in the last day: its wait":                 {ends: ends(80 * time.Hour), due: monday.Add(72 * time.Hour)},
		"at the sale's end, it falls after it: earlier":      {ends: ends(72 * time.Hour), due: monday.Add(48 * time.Hour), lastCall: true},
		"the last day had begun at the mail before: at once": {ends: ends(time.Hour), due: monday.Add(-23 * time.Hour), lastCall: true},
	} {
		t.Run(name, func(t *testing.T) {
			at, lastCall, err := scenario.Due(1, monday, sale.ends)
			require.NoError(t, err)
			assert.Equal(t, sale.due, at)
			assert.Equal(t, sale.lastCall, lastCall)
		})
	}

	at, _, err := scenario.Due(0, monday, ends(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, monday.Add(2*time.Hour), at, "a step that is no last call keeps its wait in a sale")
}

func TestAPlayerReadsItsLanguageElseEnglish(t *testing.T) {
	snapshot := scenarios.TestFlagWaiting()
	french := snapshot.Steps[0].Words[scenarios.English]
	french.One.Subject = "{flag} vous attend !"
	snapshot.Steps[0].Words["fr"] = french
	scenario := scenarios.Restored(snapshot)

	words, tag, err := scenario.Words(0, scenarios.One, "fr")
	require.NoError(t, err)
	assert.Equal(t, scenarios.Tag("fr"), tag)
	assert.Equal(t, "Kurdistan vous attend !", words.Filled(scenarios.Values{Flag: "Kurdistan"}).Subject)

	words, tag, err = scenario.Words(1, scenarios.One, "fr")
	require.NoError(t, err)
	assert.Equal(t, scenarios.English, tag, "the second step has no words in French")
	assert.Equal(t, "Claim Kurdistan before someone else does", words.Filled(scenarios.Values{Flag: "Kurdistan"}).Subject)
}

func TestTheWordsAreFilledAtTheSend(t *testing.T) {
	scenario := scenarios.Restored(scenarios.TestFlagWaiting())

	words, _, err := scenario.Words(1, scenarios.SaleSeveral, scenarios.English)
	require.NoError(t, err)
	filled := words.Filled(scenarios.Values{Count: 7, More: 2, SalePercent: 50, SaleEndsIn: "5 hours"})

	assert.Equal(t, scenarios.Filled{
		Subject: "Last day: −50% on your flags", Headline: "Last day: −50% on your flags",
		Line:   "Approved. Pay and they go on the map at their capitals. The sale ends in 5 hours.",
		Button: "Open", Fine: "Until they're paid, other players can take the names.", More: "and 2 more",
	}, filled)

	words, _, err = scenario.Words(0, scenarios.One, scenarios.English)
	require.NoError(t, err)
	assert.Equal(t, "Rennes is waiting!", words.Filled(scenarios.Values{Flag: "Rennes\r\n"}).Subject,
		"a subject is one header line, whatever a name holds")
}

func TestTheVersionIsOneItemOrSeveralWithASaleOrNone(t *testing.T) {
	assert.Equal(t, scenarios.One, scenarios.KindOf(1, false))
	assert.Equal(t, scenarios.Several, scenarios.KindOf(2, false))
	assert.Equal(t, scenarios.SaleOne, scenarios.KindOf(1, true))
	assert.Equal(t, scenarios.SaleSeveral, scenarios.KindOf(6, true))
}

func TestAnEditSaysWhatItChanges(t *testing.T) {
	before := scenarios.TestFlagWaiting()
	after := scenarios.TestFlagWaiting()
	after.On = false
	after.Steps = after.Steps[:1]
	after.Steps[0].Wait = 3 * time.Hour
	words := after.Steps[0].Words[scenarios.English]
	words.One.Subject = "{flag} waits"
	after.Steps[0].Words = map[scenarios.Tag]scenarios.WordsSnapshot{scenarios.English: words, "fr": words}

	assert.Equal(t, []string{
		"on: on → off",
		"step 1 wait: 2h0m0s → 3h0m0s",
		`step 1 en one subject: "{flag} is waiting!" → "{flag} waits"`,
		"step 1 words in fr added",
		"step 2 removed",
	}, scenarios.Changes(before, after))
	assert.Empty(t, scenarios.Changes(before, scenarios.TestFlagWaiting()))
	assert.Equal(t, []string{"a new scenario, flag-waiting, over flag-waiting, on, with 2 steps"},
		scenarios.Changes(scenarios.Snapshot{}, before))
}
