package shared_scope_takes_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_shared_scope_takes_handler/shared_scope_takes_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type memory []ledger.Entry

func (m memory) ReplayEntries(see func(ledger.Entry)) {
	for _, entry := range m {
		see(entry)
	}
}

var (
	now   = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	ana   = ledger.AccountID(uuid.MustParse("00000000-0000-4000-8000-00000000000a"))
	bob   = ledger.AccountID(uuid.MustParse("00000000-0000-4000-8000-00000000000b"))
	cid   = ledger.AccountID(uuid.MustParse("00000000-0000-4000-8000-00000000000c"))
	other = clicks.World.On(clicks.TestBoard + 1)
)

func entry(kind string, account ledger.AccountID, scope string, tile uint32, ago time.Duration) ledger.Entry {
	return ledger.Entry{
		Stage: clicks.WorldStage, Kind: kind, Tile: tile, Scope: scope, Account: account.String(), Country: "fr",
		At: now.Add(-ago),
	}
}

func query(entries memory) *shared_scope_takes_query.MemoryQuery {
	grounds := clicks.GroundsOf{clicks.TestBoard: clicks.NamedGround("earth-1", clicks.BordersOf(3), clicks.NewCapitals(map[string]uint32{}))}
	return shared_scope_takes_query.NewMemoryQuery(entries, grounds, 72*time.Hour, cptime.NewFixedClock(now))
}

func take(account ledger.AccountID, scope string, tile uint32, ago time.Duration, board string) *planetv1.ScopeTake {
	return &planetv1.ScopeTake{
		AccountId: account.String(), At: timestamppb.New(now.Add(-ago)), TileId: tile, CountryId: "fr", Scope: scope, Board: board,
	}
}

func TestTheRingIsTheAccountAndEveryAccountOnOneOfItsScopesWithAllTheirTakes(t *testing.T) {
	forgotten := entry("strike", bob, "203.0.113.9", 4, 3*time.Hour)
	forgotten.Forgotten = true
	elsewhere := entry("take", bob, "2001:db8:2::", 5, time.Hour)
	elsewhere.Stage = other
	guest := entry("take", ana, "198.51.100.1", 9, 4*time.Hour)
	guest.Account = ""

	answer, err := query(memory{
		entry("take", ana, "198.51.100.1", 1, 80*time.Hour),
		entry("take", ana, "198.51.100.1", 1, 5*time.Hour),
		guest,
		entry("spread", bob, "198.51.100.1", 2, 4*time.Hour),
		forgotten,
		entry("fortify", bob, "198.51.100.1", 2, 4*time.Hour),
		entry("bomb", cid, "203.0.113.9", 6, 2*time.Hour),
		elsewhere,
	}).SharedScopeTakes(ana)
	require.NoError(t, err)

	assert.True(t, proto.Equal(&planetv1.GetSharedScopeTakesResponse{
		Since: timestamppb.New(now.Add(-72 * time.Hour)),
		Until: timestamppb.New(now),
		Takes: []*planetv1.ScopeTake{
			take(ana, "198.51.100.1", 1, 5*time.Hour, "earth-1"),
			take(bob, "198.51.100.1", 2, 4*time.Hour, "earth-1"),
			take(bob, "203.0.113.9", 4, 3*time.Hour, "earth-1"),
			take(bob, "2001:db8:2::", 5, time.Hour, ""),
		},
	}, answer), "a take past the window, with no account, or drawn by the game is none; cid shares no scope of ana's, "+
		"bob's takes elsewhere and a forgotten one are his: %v", answer)
}

func TestAnAccountThatNeverTookIsAloneAndHasNoTake(t *testing.T) {
	answer, err := query(memory{entry("take", bob, "198.51.100.1", 2, time.Hour)}).SharedScopeTakes(ana)
	require.NoError(t, err)

	assert.Empty(t, answer.GetTakes())
}

func TestAKindTheLedgerDoesNotKnowFailsTheRead(t *testing.T) {
	_, err := query(memory{entry("teleport", ana, "198.51.100.1", 1, time.Hour)}).SharedScopeTakes(ana)

	require.ErrorIs(t, err, ledger.ErrUnknownKind)
}
