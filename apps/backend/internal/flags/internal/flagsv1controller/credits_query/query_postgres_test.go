package credits_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/postgres_flag_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/postgres_credit_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/grant_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/credits/usecases/use_credit_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/flagsv1controller/credits_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/postgres_grant_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/grants/usecases/grant_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/judgements/postgres_judgement_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions/postgres_submission_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	now = time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ada = catalog.AccountID{15: 1}
	bob = catalog.AccountID{15: 2}
)

func TestACreditIsHeldUntilItsTimeGoesToAFlag(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "flags", migrations.FS)
	clock := cptime.NewFixedClock(now)
	flags := postgres_flag_store.New(db)
	require.NoError(t, flags.Save(t.Context(), catalog.HeldFlag("r-0000000001", "Rennes", ada, now)))
	store := postgres_credit_store.New(db)
	grant := grant_credit_usecase.New(clock, db, store)
	for _, in := range []grant_credit_usecase.In{
		{Credit: "coins:1", Account: ada, Period: grants.Month, Source: credits.Coins},
		{Credit: "operator:2", Account: ada, Period: grants.Week, Source: credits.Operator},
		{Credit: "coins:3", Account: bob, Period: grants.Year, Source: credits.Coins},
	} {
		require.NoError(t, grant.Execute(t.Context(), in))
		clock.Advance(time.Minute)
	}
	grantTime := grant_time_usecase.New(catalog.NewOpening(&catalog.Sequence{}, clock), clock, db,
		grant_time_usecase.Stores{
			Grants: postgres_grant_store.New(db), Submissions: postgres_submission_store.New(db),
			Judgements: postgres_judgement_store.New(db), Flags: flags,
		}, cpoutbox.New(db))
	useCredit := use_credit_usecase.New(clock, db, store, grantTime)
	before, err := flags.Flag(t.Context(), "r-0000000001")
	require.NoError(t, err)

	require.NoError(t, useCredit.Execute(t.Context(), use_credit_usecase.In{
		Account: ada.String(), Linked: true, Credit: "coins:1", Target: grants.FlagTarget("r-0000000001"),
	}))
	require.ErrorIs(t, useCredit.Execute(t.Context(), use_credit_usecase.In{
		Account: bob.String(), Linked: true, Credit: "coins:3", Target: grants.FlagTarget("r-0000000001"),
	}), catalog.ErrHeld, "an open flag another account holds")

	flag, err := flags.Flag(t.Context(), "r-0000000001")
	require.NoError(t, err)
	assert.Equal(t, before.TakeSnapshot().EndsAt.AddDate(0, 1, 0), flag.TakeSnapshot().EndsAt, "a month later")

	query := credits_query.NewPostgresQuery(db)
	held, err := query.Held(t.Context(), ada)
	require.NoError(t, err)
	require.Len(t, held, 1)
	assert.True(t, proto.Equal(&flagsv1.Credit{
		Id: "operator:2", Period: flagsv1.TimePeriod_TIME_PERIOD_WEEK,
		Source: flagsv1.CreditSource_CREDIT_SOURCE_OPERATOR, GrantedAt: timestamppb.New(now.Add(time.Minute)),
	}, held[0]), "%v", held[0])

	every, err := query.Every(t.Context(), ada)
	require.NoError(t, err)
	require.Len(t, every, 2)
	assert.Equal(t, "operator:2", every[0].GetId(), "the latest first")
	assert.True(t, proto.Equal(&flagsv1.Credit{
		Id: "coins:1", Period: flagsv1.TimePeriod_TIME_PERIOD_MONTH, Source: flagsv1.CreditSource_CREDIT_SOURCE_COINS,
		GrantedAt: timestamppb.New(now), UsedAt: timestamppb.New(now.Add(3 * time.Minute)), Flag: "r-0000000001",
	}, every[1]), "%v", every[1])

	held, err = query.Held(t.Context(), bob)
	require.NoError(t, err)
	assert.Len(t, held, 1, "a refused use leaves it held")
}
