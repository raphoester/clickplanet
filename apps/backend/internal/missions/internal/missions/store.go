package missions

import (
	"context"
	"fmt"
	"time"
)

type Store interface {
	// The account's missions drawn since, in the order drawn, with the number of the last one ever drawn.
	Slate(ctx context.Context, account AccountID, since time.Time) (Slate, error)
	// The first mission kept under its number for the account wins: one drawn again under it keeps nothing.
	Keep(ctx context.Context, account AccountID, mission DrawnSnapshot) error
	ChangeSlate(ctx context.Context, account AccountID, since time.Time, change func(Slate) Slate) error
	PaidInAll(ctx context.Context, account AccountID) (uint64, error)
	// Every mission the account has done, paid or not.
	DoneBy(ctx context.Context, account AccountID) (Done, error)
	// The accounts that have done at least one mission, after the one given, in order, a page of at most limit.
	DoneAfter(ctx context.Context, after AccountID, limit int) ([]AccountDone, error)

	DeleteAccount(ctx context.Context, account AccountID) error
}

type Planet interface {
	World(ctx context.Context) (World, error)
}

type Allegiances interface {
	FlagOf(ctx context.Context, account AccountID) (string, error)
}

func NewBriefing(store Store, planet Planet, allegiances Allegiances, rules func() Rules) Briefing {
	return Briefing{store: store, planet: planet, allegiances: allegiances, rules: rules}
}

// Briefing keeps an account's slate full: what is due is drawn at its read or its fact, for the flag the account plays
// then, from the map then. An account that never pledged a flag is drawn none.
type Briefing struct {
	store       Store
	planet      Planet
	allegiances Allegiances
	rules       func() Rules
}

func (b Briefing) Of(ctx context.Context, account AccountID, at time.Time) (Slate, error) {
	return b.of(ctx, account, at, false)
}

// OfPlayer must also authorize an already complete slate. Do not clear the
// stored missions or reroll them on return. A historical fact already in
// flight still counts at its original time, without an extra RPC per click.
func (b Briefing) OfPlayer(ctx context.Context, account AccountID, at time.Time) (Slate, error) {
	return b.of(ctx, account, at, true)
}

func (b Briefing) of(ctx context.Context, account AccountID, at time.Time, forPlayer bool) (Slate, error) {
	slate, err := b.store.Slate(ctx, account, Since(at))
	if err != nil {
		return Slate{}, err //nolint:wrapcheck // the store named it.
	}
	due := slate.Due(at, b.rules())
	if due == 0 && !forPlayer {
		return slate, nil
	}

	flag, err := b.allegiances.FlagOf(ctx, account)
	if err != nil {
		return Slate{}, fmt.Errorf("failed to read the flag the account plays for: %w", err)
	}
	if flag == "" {
		return Slate{}, nil
	}
	if due == 0 {
		return slate, nil
	}
	world, err := b.planet.World(ctx)
	if err != nil {
		return Slate{}, fmt.Errorf("failed to read the map to draw %s's missions: %w", flag, err)
	}
	open := slate.OpenKinds(at)
	for number := slate.Next(); number < slate.Next()+due; number++ {
		mission := Draw(account, number, flag, world, open)
		open = append(open, mission.order.kind())
		if err := b.store.Keep(ctx, account, DrawnSnapshot{Mission: mission.Snapshot(), Number: number, DrawnAt: at}); err != nil {
			return Slate{}, err //nolint:wrapcheck // the store named it.
		}
	}
	return b.store.Slate(ctx, account, Since(at)) //nolint:wrapcheck // the store named it.
}
