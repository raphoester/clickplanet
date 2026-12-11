package keep_unlocks_handler_test

import (
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	bonusesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/bonuses/v1"
	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonuses"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/bonusesv1controller/keep_unlocks_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/unlocks/inmemory_unlock_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/bonuses/internal/unlocks/usecases/keep_unlocks_usecase"
)

const ada = "0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a11"

var (
	monday  = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)
	tuesday = monday.Add(24 * time.Hour)
)

func setUp() (keep_unlocks_handler.KeepUnlocksHandler, *inmemory_unlock_store.Store) {
	store := inmemory_unlock_store.New()
	return keep_unlocks_handler.New(keep_unlocks_usecase.New(store)), store
}

func unlocked(at time.Time, kinds ...planetv1.BonusKind) *connect.Request[bonusesv1.KeepUnlocksRequest] {
	return connect.NewRequest(&bonusesv1.KeepUnlocksRequest{AccountId: ada, Kinds: kinds, DecidedAt: timestamppb.New(at)})
}

func kept(t *testing.T, store *inmemory_unlock_store.Store) bonuses.Unlocked {
	t.Helper()

	unlocked, err := store.Unlocked(t.Context(), ada)
	require.NoError(t, err)
	return unlocked
}

func TestTheKindsAreReadInPlanetsWords(t *testing.T) {
	handler, store := setUp()

	_, err := handler.KeepUnlocks(t.Context(), unlocked(monday, planetv1.BonusKind_BONUS_KIND_ENCLOSE_CLICKS, planetv1.BonusKind_BONUS_KIND_BOMB))

	require.NoError(t, err)
	assert.ElementsMatch(t, bonuses.Unlocked{bonuses.KindEncloseClicks, bonuses.KindBomb}, kept(t, store))
}

func TestACallMadeTwiceLateOrOutOfOrderKeepsTheLatest(t *testing.T) {
	handler, store := setUp()
	spread, shields := planetv1.BonusKind_BONUS_KIND_SPREAD_CLICKS, planetv1.BonusKind_BONUS_KIND_SHIELDS

	for _, req := range []*connect.Request[bonusesv1.KeepUnlocksRequest]{
		unlocked(tuesday, spread, shields), unlocked(monday, spread), unlocked(tuesday, spread, shields),
	} {
		_, err := handler.KeepUnlocks(t.Context(), req)
		require.NoError(t, err)
	}

	assert.ElementsMatch(t, bonuses.Unlocked{bonuses.KindSpreadClicks, bonuses.KindShields}, kept(t, store))
}

func TestWhatDoesNotReadIsInvalidEachTime(t *testing.T) {
	for name, req := range map[string]*connect.Request[bonusesv1.KeepUnlocksRequest]{
		"a bad account":                 connect.NewRequest(&bonusesv1.KeepUnlocksRequest{AccountId: "ada", DecidedAt: timestamppb.New(monday)}),
		"a kind the bonuses never draw": unlocked(monday, planetv1.BonusKind_BONUS_KIND_UNSPECIFIED),
		"no time":                       connect.NewRequest(&bonusesv1.KeepUnlocksRequest{AccountId: ada}),
	} {
		handler, store := setUp()

		for range 2 {
			_, err := handler.KeepUnlocks(t.Context(), req)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		}
		assert.Empty(t, kept(t, store), name)
	}
}
