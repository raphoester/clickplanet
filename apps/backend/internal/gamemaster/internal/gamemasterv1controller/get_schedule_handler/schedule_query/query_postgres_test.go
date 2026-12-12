package schedule_query_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	gamemasterv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/gamemaster/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/gamemasterv1controller/get_schedule_handler/schedule_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule"
	"github.com/raphoester/clickplanet.lol-backend/internal/gamemaster/internal/schedule/postgres_entry_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var server cppgtest.Server

func TestMain(m *testing.M) { server.Run(m) }

var (
	finale     = time.Date(2026, 10, 30, 21, 0, 0, 0, time.UTC)
	battleEnds = finale.Add(2 * time.Hour)
	madeAt     = finale.Add(-time.Hour)
	seasonEnds = time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	// Season 0's finale is seeded.
	seeded = &gamemasterv1.ScheduledFinale{
		Season: 0, Finale: &gamemasterv1.SeasonFinale{
			Length: durationpb.New(2 * time.Hour), RuleSet: "rush", Description: "Triple points.", Times: 3,
		},
		StartsAt: timestamppb.New(seasonEnds.Add(-2 * time.Hour)), EndsAt: timestamppb.New(seasonEnds),
	}
	rush = schedule.EntryID(uuid.UUID{15: 1})
	calm = schedule.EntryID(uuid.UUID{15: 2})
)

func keep(t *testing.T, store *postgres_entry_store.Store, entries ...schedule.EntrySnapshot) {
	t.Helper()
	for _, entry := range entries {
		require.NoError(t, store.Save(t.Context(), entry.Restore()))
	}
}

func TestEveryEntryIsListedByStartWithWhatPlaysNow(t *testing.T) {
	db := server.OpenNewSchema(t, "gamemaster", migrations.FS)
	keep(t, postgres_entry_store.New(db, &sync.Mutex{}),
		schedule.EntrySnapshot{
			ID: calm, Set: "calm", Kind: schedule.Plain, StartsAt: finale.Add(10 * time.Minute), EndsAt: finale.Add(30 * time.Minute),
			Priority: 2, MadeAt: madeAt,
		},
		schedule.EntrySnapshot{
			ID: rush, Set: "rush", Kind: schedule.Battle, Description: "Triple points.", StartsAt: finale, EndsAt: battleEnds,
			Priority: 1, Times: 3, MadeAt: madeAt,
		},
	)

	answer, err := schedule_query.NewPostgresQuery(db, cptime.NewFixedClock(finale.Add(15*time.Minute))).Schedule(t.Context())
	require.NoError(t, err)

	assert.True(t, proto.Equal(&gamemasterv1.GetScheduleResponse{
		Entries: []*gamemasterv1.Entry{
			{
				Id: rush.String(), RuleSet: "rush", Kind: gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, Description: "Triple points.",
				StartsAt: timestamppb.New(finale), EndsAt: timestamppb.New(battleEnds), Priority: 1, MadeAt: timestamppb.New(madeAt),
				Times: 3,
			},
			{
				Id: calm.String(), RuleSet: "calm", Kind: gamemasterv1.EntryKind_ENTRY_KIND_PLAIN,
				StartsAt: timestamppb.New(finale.Add(10 * time.Minute)), EndsAt: timestamppb.New(finale.Add(30 * time.Minute)),
				Priority: 2, MadeAt: timestamppb.New(madeAt),
			},
		},
		Playing: &gamemasterv1.Playing{
			RuleSet: "calm", Since: timestamppb.New(finale.Add(10 * time.Minute)), EntryId: calm.String(),
			Kind: gamemasterv1.EntryKind_ENTRY_KIND_PLAIN,
		},
		Finales: []*gamemasterv1.ScheduledFinale{seeded},
	}, answer), "%v", answer)
}

func TestWhileASeasonsFinalePlaysItNamesTheSeasonAndNoEntry(t *testing.T) {
	db := server.OpenNewSchema(t, "gamemaster", migrations.FS)
	keep(t, postgres_entry_store.New(db, &sync.Mutex{}), schedule.EntrySnapshot{
		ID: calm, Set: "calm", Kind: schedule.Plain, StartsAt: finale, EndsAt: seasonEnds.Add(time.Hour), Priority: 9, MadeAt: madeAt,
	})

	answer, err := schedule_query.NewPostgresQuery(db, cptime.NewFixedClock(seasonEnds.Add(-time.Hour))).Schedule(t.Context())
	require.NoError(t, err)

	zero := uint32(0)
	assert.True(t, proto.Equal(&gamemasterv1.Playing{
		RuleSet: "rush", Since: seeded.GetStartsAt(), Kind: gamemasterv1.EntryKind_ENTRY_KIND_BATTLE, FinaleSeason: &zero,
	}, answer.GetPlaying()), "%v", answer.GetPlaying())
}

func TestWithNoEntryRunningDefaultPlaysAndNamesNone(t *testing.T) {
	db := server.OpenNewSchema(t, "gamemaster", migrations.FS)
	keep(t, postgres_entry_store.New(db, &sync.Mutex{}),
		schedule.EntrySnapshot{
			ID: rush, Set: "rush", Kind: schedule.Battle, StartsAt: finale, EndsAt: battleEnds, Priority: 1, Times: 3, MadeAt: madeAt,
		})

	answer, err := schedule_query.NewPostgresQuery(db, cptime.NewFixedClock(battleEnds.Add(time.Minute))).Schedule(t.Context())
	require.NoError(t, err)

	assert.True(t, proto.Equal(&gamemasterv1.Playing{
		RuleSet: "default", Since: timestamppb.New(battleEnds), Kind: gamemasterv1.EntryKind_ENTRY_KIND_PLAIN,
	}, answer.GetPlaying()))
}
