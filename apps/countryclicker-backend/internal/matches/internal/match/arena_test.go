package match_test

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/match"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
)

var arenaFlags = []ground.Flag{"fr", "de", "pl", "br", "us", "ng", "in", "cn", "eg", "ar"}

type tally struct {
	neutral, enemy, strikes, boxes, wasted, spreads, enclosures, viruses, bombs, shields, refills, knockOuts, cut int
	played                                                                                                        time.Duration
	looted                                                                                                        map[match.Kind]int
	ends                                                                                                          map[match.EndReason]int
}

func (t *tally) take(owners []match.Owner, take match.Take) {
	switch {
	case take.Struck:
		t.strikes++
	case owners[take.Tile-1] == 0:
		t.neutral++
	default:
		t.enemy++
	}
	owners[take.Tile-1] = take.Owner
}

func (t *tally) fall(owners []match.Owner, fall match.Fall) {
	t.cut += len(fall.Cut)
	for _, tile := range fall.Cut {
		owners[tile-1] = 0
	}
	for _, knockOut := range fall.KnockOuts {
		t.knockOuts++
		for _, tile := range knockOut.Taken {
			owners[tile-1] = match.Owner(knockOut.By + 1)
		}
		for _, tile := range append(knockOut.Cleared, knockOut.Cut...) {
			owners[tile-1] = 0
		}
	}
}

func (t *tally) add(owners []match.Owner, change match.Change) {
	switch {
	case change.Take != nil:
		t.take(owners, *change.Take)
		t.fall(owners, change.Take.Fall)
	case change.Claim != nil:
		switch change.Claim.Kind {
		case match.Spread:
			t.spreads++
		case match.Enclose:
			t.enclosures++
		case match.Virus, match.Bomb:
		}
		for _, take := range change.Claim.Takes {
			owners[take.Tile-1] = take.Owner
		}
		t.fall(owners, change.Claim.Fall)
	case change.Blast != nil:
		t.bombs++
		for _, tile := range change.Blast.Cleared {
			owners[tile-1] = 0
		}
		t.fall(owners, change.Blast.Fall)
	case change.Placement != nil:
		t.shields++
	case change.Refill != nil:
		t.refills++
	case change.Loot != nil:
		t.boxes++
		t.looted[change.Loot.Kind] += change.Loot.Gained
		if change.Loot.Gained == 0 {
			t.wasted++
		}
	}
}

// coach is each nation's mind in an arena: every bot plays at one pace.
type coach func(nation int) match.Mind

const pace = rules.BotTurn

// quotaRules is the rules with the clicks of the rules table: 20261219100000_click_quota.
func quotaRules() rules.Rules {
	r := defaultRules()
	r.ClickBurst, r.ClicksPerSec, r.EnemyClickCost = 45, 2, 2
	return r
}

func playArena(g *ground.Ground, r rules.Rules, flag ground.Flag, seed uint64, minds coach) (match.Result, tally, error) {
	all := newTally()
	random := rand.New(rand.NewPCG(seed, seed+1)) //nolint:gosec // bots, not secrets.
	m, err := match.Arena(match.ID(uuid.New()), g, r, flag, start, random)
	if err != nil {
		return match.Result{}, all, fmt.Errorf("an arena of %s: %w", flag, err)
	}
	for nation := range m.Snapshot().Nations {
		m.Coach(nation, minds(nation), pace)
	}
	owners := m.Snapshot().Owners
	at := start
	for ; m.Phase() == match.Playing; at = at.Add(100 * time.Millisecond) {
		for _, change := range m.Tick(at, random).Changes {
			all.add(owners, change)
		}
	}
	for _, seat := range m.Snapshot().Seats {
		all.viruses -= seat.Charges.Viruses
	}
	all.viruses += all.looted[match.Virus]
	all.played += at.Sub(start)
	result := m.Result()
	all.ends[result.Reason]++
	return result, all, nil
}

func newTally() tally {
	return tally{looted: map[match.Kind]int{}, ends: map[match.EndReason]int{}}
}

func (t *tally) merge(other tally) {
	t.neutral += other.neutral
	t.enemy += other.enemy
	t.strikes += other.strikes
	t.boxes += other.boxes
	t.wasted += other.wasted
	t.spreads += other.spreads
	t.enclosures += other.enclosures
	t.viruses += other.viruses
	t.bombs += other.bombs
	t.shields += other.shields
	t.refills += other.refills
	t.knockOuts += other.knockOuts
	t.cut += other.cut
	t.played += other.played
	for kind, n := range other.looted {
		t.looted[kind] += n
	}
	for reason, n := range other.ends {
		t.ends[reason] += n
	}
}

func mindOf(t *testing.T, d rules.Difficulty) match.Mind {
	t.Helper()
	mind, err := match.PlanOf(d)
	require.NoError(t, err)
	return mind
}

// arena plays the matches side by side, the seed of each its index, and answers each one's result and their tally.
func arena(t *testing.T, g *ground.Ground, r rules.Rules, matches int, minds func(seed int) coach) ([]match.Result, tally) {
	t.Helper()
	results, tallies, errs := make([]match.Result, matches), make([]tally, matches), make([]error, matches)
	var wg sync.WaitGroup
	for seed := range matches {
		wg.Go(func() {
			results[seed], tallies[seed], errs[seed] = playArena(g, r, arenaFlags[seed%len(arenaFlags)], uint64(seed), minds(seed))
		})
	}
	wg.Wait()
	all := newTally()
	for seed := range matches {
		require.NoError(t, errs[seed])
		all.merge(tallies[seed])
	}
	return results, all
}

func TestTheBotsLootAndUseEveryCharge(t *testing.T) {
	g := boardGround(t)
	r := quotaRules()
	r.CapitalShields = g.CapitalShields()
	for name, mind := range map[string]match.Mind{"random": match.Legacy(), "normal": mindOf(t, rules.Normal)} {
		_, all := arena(t, g, r, 10, func(int) coach { return func(int) match.Mind { return mind } })
		t.Logf("%s: %+v", name, all)
		if name == "normal" {
			for kind, used := range map[string]int{
				"boxes": all.boxes, "spreads": all.spreads, "enclosures": all.enclosures, "viruses": all.viruses, "bombs": all.bombs,
				"shields": all.shields, "refills": all.refills, "knock-outs": all.knockOuts,
			} {
				assert.Positive(t, used, kind)
			}
		}
	}
}

// duel plays matches of one nation coached by champion against the others by rival, the champion's nation turning
// from match to match, and answers how many the champion won.
func duel(t *testing.T, g *ground.Ground, r rules.Rules, matches int, champion, rival match.Mind) (int, tally) {
	t.Helper()
	results, all := arena(t, g, r, matches, func(seed int) coach {
		return func(nation int) match.Mind {
			if nation == seed%r.Nations() {
				return champion
			}
			return rival
		}
	})
	wins := 0
	for seed, result := range results {
		if result.Winner == seed%r.Nations() {
			wins++
		}
	}
	return wins, all
}

const duels = 200

func duelRules(t *testing.T, nations int) (*ground.Ground, rules.Rules) {
	t.Helper()
	g := boardGround(t)
	r := quotaRules()
	r.Seats, r.CapitalShields = 3*nations, g.CapitalShields()
	return g, r
}

func TestHardBotsBeatNormalBots(t *testing.T) {
	g, r := duelRules(t, 2)

	wins, all := duel(t, g, r, duels, mindOf(t, rules.Hard), mindOf(t, rules.Normal))

	t.Logf("hard won %d of %d, %v a match, %v", wins, duels, all.played/duels, all.ends)
	assert.GreaterOrEqual(t, wins, duels*13/20)
}

func TestNormalBotsBeatRandomBots(t *testing.T) {
	g, r := duelRules(t, 2)

	wins, all := duel(t, g, r, duels, mindOf(t, rules.Normal), match.Legacy())

	t.Logf("normal won %d of %d, %v a match, %v", wins, duels, all.played/duels, all.ends)
	assert.GreaterOrEqual(t, wins, duels*7/10)
}

func TestInAFreeForAllHardBotsWinMoreThanTheirShare(t *testing.T) {
	g, r := duelRules(t, 4)

	wins, all := duel(t, g, r, duels, mindOf(t, rules.Hard), mindOf(t, rules.Normal))

	t.Logf("hard won %d of %d, %v a match, %v", wins, duels, all.played/duels, all.ends)
	assert.Greater(t, wins, duels/4)
}

func TestInAFreeForAllNormalBotsBeatRandomBots(t *testing.T) {
	g, r := duelRules(t, 4)

	wins, all := duel(t, g, r, duels, mindOf(t, rules.Normal), match.Legacy())

	t.Logf("normal won %d of %d, %v a match, %v", wins, duels, all.played/duels, all.ends)
	assert.Greater(t, wins, duels/4)
}
