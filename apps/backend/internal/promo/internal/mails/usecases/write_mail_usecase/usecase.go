// Package write_mail_usecase is a step's mail in one version and language as it would go now, for the operator to
// look at or to send to itself: filled with a player's items or with samples, and the running sale or a sample one.
package write_mail_usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/keys"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mails"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/sales"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ErrNotInAudience = errors.New("the scenario's audience names no item for this account")
	ErrUnknownKind   = errors.New("no such version: one, several, saleOne or saleSeveral")
)

type Scenarios interface {
	Scenario(ctx context.Context, name scenarios.Name) (scenarios.Scenario, error)
}

type Keys interface {
	KeyFor(ctx context.Context, account accounts.AccountID) (keys.Key, error)
}

func New(
	store Scenarios, members map[audiences.Name]audiences.Audience, sale sales.Reader, keys Keys, ids mailings.IDProvider,
	links mails.Links, clock cptime.Clock,
) UseCase {
	return UseCase{store: store, audiences: members, sale: sale, keys: keys, ids: ids, links: links, clock: clock}
}

type UseCase struct {
	store     Scenarios
	audiences map[audiences.Name]audiences.Audience
	sale      sales.Reader
	keys      Keys
	ids       mailings.IDProvider
	links     mails.Links
	clock     cptime.Clock
}

type In struct {
	Scenario string
	// 1 for the first.
	Step     int
	Kind     scenarios.Kind
	Language scenarios.Tag
	// A player the audience names: its items now. Nil for samples.
	Account *accounts.AccountID
	// Whose Unsubscribe key the mail carries: the player's, else this one's, else a sample key nobody holds.
	Reader *accounts.AccountID
}

type Written struct {
	mails.Composed
	Language scenarios.Tag
}

// A key of the right shape that no account holds: its link says so.
const sampleKey keys.Key = "00000000000000000000000000000000"

func (u UseCase) Write(ctx context.Context, in In) (Written, error) {
	now := u.clock.Now()
	name, err := scenarios.NameOf(in.Scenario)
	if err != nil {
		return Written{}, fmt.Errorf("%w: %q", scenarios.ErrUnknownScenario, in.Scenario)
	}
	scenario, err := u.store.Scenario(ctx, name)
	if err != nil {
		return Written{}, err //nolint:wrapcheck // the store names it.
	}
	if !knownKind(in.Kind) {
		return Written{}, fmt.Errorf("%w: %q", ErrUnknownKind, in.Kind)
	}
	language := in.Language
	if language == "" {
		language = scenarios.English
	}
	words, read, err := scenario.Words(in.Step-1, in.Kind, language)
	if err != nil {
		return Written{}, err //nolint:wrapcheck // the scenario names it.
	}
	audience, ok := u.audiences[scenario.Audience()]
	if !ok {
		return Written{}, fmt.Errorf("%w: %s", audiences.ErrUnknownAudience, scenario.Audience())
	}

	items := u.samples(in.Kind)
	key := sampleKey
	switch {
	case in.Account != nil:
		members, err := audience.Members(ctx, now)
		if err != nil {
			return Written{}, fmt.Errorf("failed to read the audience %s: %w", scenario.Audience(), err)
		}
		if items = members[*in.Account]; len(items) == 0 {
			return Written{}, fmt.Errorf("%w: %s in %s", ErrNotInAudience, *in.Account, scenario.Audience())
		}
		if key, err = u.keys.KeyFor(ctx, *in.Account); err != nil {
			return Written{}, err //nolint:wrapcheck // the store names it.
		}
	case in.Reader != nil:
		if key, err = u.keys.KeyFor(ctx, *in.Reader); err != nil {
			return Written{}, err //nolint:wrapcheck // the store names it.
		}
	}
	if in.Kind == scenarios.One || in.Kind == scenarios.SaleOne {
		items = items[:1]
	}

	var sale *sales.Sale
	if in.Kind == scenarios.SaleOne || in.Kind == scenarios.SaleSeveral {
		if sale, err = u.saleOrSample(ctx, now); err != nil {
			return Written{}, err
		}
	}
	composed, err := u.links.Compose(mails.Letter{
		Words: words, Kind: in.Kind, Items: items, More: audience.More(), Sale: sale, Mail: u.ids.NewMailID(), Key: key,
		Now: now,
	})
	if err != nil {
		return Written{}, err //nolint:wrapcheck // the composer names it.
	}
	return Written{Composed: composed, Language: read}, nil
}

func knownKind(kind scenarios.Kind) bool {
	for _, known := range scenarios.Kinds() {
		if kind == known {
			return true
		}
	}
	return false
}

// The page's own flags, seven, so a version of several shows its five rows and "and 2 more".
func (u UseCase) samples(kind scenarios.Kind) []audiences.Item {
	countries := []struct{ code, name string }{
		{"fr", "France"},
		{"br", "Brazil"},
		{"jp", "Japan"},
		{"ca", "Canada"},
		{"mx", "Mexico"},
		{"in", "India"},
		{"de", "Germany"},
	}
	at := u.clock.Now().Add(-3 * time.Hour)
	items := make([]audiences.Item, 0, len(countries))
	for _, country := range countries {
		items = append(items, audiences.NewItem(audiences.ItemID("sample-"+country.code), country.name,
			u.links.Page+"/static/countries/png100px/"+country.code+".png",
			u.links.Page+"/play?submission=sample-"+country.code, at))
	}
	if kind == scenarios.One || kind == scenarios.SaleOne {
		return items[:1]
	}
	return items
}

// The running sale, or a sample one: half off for 2 days, over the shop's plans or sample ones.
func (u UseCase) saleOrSample(ctx context.Context, now time.Time) (*sales.Sale, error) {
	running, err := u.sale.Sale(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // the adapter names it.
	}
	if running != nil {
		return running, nil
	}
	sample := sales.New(50, now.Add(2*24*time.Hour+time.Hour),
		sales.Plan{Period: "week", Amount: 400, Currency: "eur"},
		sales.Plan{Period: "month", Amount: 1000, Currency: "eur"},
		sales.Plan{Period: "year", Amount: 6000, Currency: "eur"})
	return &sample, nil
}
