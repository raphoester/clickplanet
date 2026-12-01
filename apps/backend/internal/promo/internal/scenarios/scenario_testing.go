//go:build testing

package scenarios

import (
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
)

// TestFlagWaiting is the scenario promo's migration seeds, word for word: the store's test holds the seed to it.
func TestFlagWaiting() Snapshot {
	one := func(subject string) VersionSnapshot {
		return VersionSnapshot{
			Subject: subject, Headline: subject, Line: "Approved. Pay and it goes on the map at its capital.",
			Button: "Open my flag", Fine: "Until it's paid, another player can take the name.",
		}
	}
	several := func(subject string) VersionSnapshot {
		return VersionSnapshot{
			Subject: subject, Headline: subject, Line: "Approved. Pay and they go on the map at their capitals.",
			Button: "Open", Fine: "Until they're paid, other players can take the names.", More: "and {flags.more} more",
		}
	}
	onSale := func(version VersionSnapshot) VersionSnapshot {
		version.Line += " The sale ends in {sale.endsIn}."
		return version
	}
	return Snapshot{
		Name: "flag-waiting", Audience: audiences.FlagWaiting, On: true, ReenterAfter: 7 * 24 * time.Hour,
		Steps: []StepSnapshot{
			{Wait: 2 * time.Hour, Words: map[Tag]WordsSnapshot{English: {
				One:         one("{flag} is waiting!"),
				Several:     several("Your flags are waiting!"),
				SaleOne:     onSale(one("−{sale.percent}% on {flag}")),
				SaleSeveral: onSale(several("−{sale.percent}% on your flags")),
			}}},
			{Wait: 3 * 24 * time.Hour, LastCall: true, Words: map[Tag]WordsSnapshot{English: {
				One:         one("Claim {flag} before someone else does"),
				Several:     several("Claim your flags before someone else does"),
				SaleOne:     onSale(one("Last day: −{sale.percent}% on {flag}")),
				SaleSeveral: onSale(several("Last day: −{sale.percent}% on your flags")),
			}}},
		},
	}
}

// Restored is a snapshot the rules take, or a panic.
func Restored(snapshot Snapshot) Scenario {
	scenario, err := snapshot.Restore()
	if err != nil {
		panic(err)
	}
	return scenario
}
