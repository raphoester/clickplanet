package add_time_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/add_time_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	openedAt = time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)
	closedAt = openedAt.Add(30 * 24 * time.Hour)
)

type fixture struct {
	store       *catalog.MemoryStore
	submissions *submissions.MemoryStore
	outbox      *cpatomic.FakeOutbox
	clock       *cptime.FixedClock
	useCase     *add_time_usecase.UseCase
}

func newFixture(t *testing.T, flag catalog.Flag) fixture {
	t.Helper()
	store, outbox, clock := catalog.NewMemoryStore(), &cpatomic.FakeOutbox{}, cptime.NewFixedClock(openedAt)
	submitted := submissions.NewMemoryStore()
	require.NoError(t, store.Save(t.Context(), flag))
	return fixture{
		store: store, submissions: submitted, outbox: outbox, clock: clock,
		useCase: add_time_usecase.New(clock, cpatomic.FakeTransactioner{},
			add_time_usecase.Stores{Flags: store, Approvals: submitted}, outbox),
	}
}

func TestTimeAddedToAnOpenFlagTellsNothing(t *testing.T) {
	f := newFixture(t, catalog.OpenFlag("r-0000000001", "Rennes", openedAt))

	added, err := f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 7})
	require.NoError(t, err)

	assert.Equal(t, openedAt.Add(37*24*time.Hour), added.EndsAt)
	assert.Empty(t, f.outbox.Recorded(), "the others know it open already")
}

func TestAFlagClosedAtItsEndComesBackOpenedAgainHoweverLongAgo(t *testing.T) {
	closed, ok := catalog.OpenFlag("r-0000000001", "Rennes", openedAt).Expired(closedAt)
	require.True(t, ok)
	f := newFixture(t, closed)
	back := closedAt.AddDate(1, 0, 0)
	f.clock.Advance(back.Sub(openedAt))

	added, err := f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 30})
	require.NoError(t, err)

	assert.Equal(t, catalog.Open, added.State)
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(
		&flagsv1.FlagOpened{Flag: "r-0000000001", Name: "Rennes", OpenedAt: timestamppb.New(back), Pin: &flagsv1.Pin{Latitude: 48.1173, Longitude: -1.6778}},
		f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestARemovedFlagComesBackOnlyWhileItsNameIsFree(t *testing.T) {
	removed, err := catalog.OpenFlag("r-0000000001", "Rennes", openedAt).Removed("Broke the rules.", closedAt)
	require.NoError(t, err)
	f := newFixture(t, removed)
	require.NoError(t, f.store.Save(t.Context(), catalog.OpenFlag("r-0000000002", "rennes", closedAt)))

	_, err = f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 30})

	require.ErrorIs(t, err, catalog.ErrNameTaken)
	kept, err := f.store.Flag(t.Context(), "r-0000000001")
	require.NoError(t, err)
	assert.Equal(t, catalog.Removed, kept.TakeSnapshot().State)
	assert.Empty(t, f.outbox.Recorded())
}

func TestARemovedFlagComesBackUnderANameAnApprovalHoldsOnlyOnceSevenDaysPassed(t *testing.T) {
	removed, err := catalog.OpenFlag("r-0000000001", "Rennes", openedAt).Removed("Broke the rules.", closedAt)
	require.NoError(t, err)
	f := newFixture(t, removed)
	approved := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.TestHolder, closedAt)
	approved.Name, approved.State, approved.Held = "RENNES", submissions.Approved, false
	f.submissions.Seed(approved)
	f.clock.Advance(closedAt.Add(7*24*time.Hour - time.Second).Sub(f.clock.Now()))

	_, err = f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 30})

	require.ErrorIs(t, err, catalog.ErrNameTaken, "approved while the removal freed it, a second under 7 days ago")
	assert.Equal(t, []catalog.Name{"Rennes"}, f.store.Locked())
	kept, err := f.store.Flag(t.Context(), "r-0000000001")
	require.NoError(t, err)
	assert.Equal(t, catalog.Removed, kept.TakeSnapshot().State)
	assert.Empty(t, f.outbox.Recorded())

	f.clock.Advance(time.Second)
	added, err := f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 30})
	require.NoError(t, err, "7 days after the approval")
	assert.Equal(t, catalog.Open, added.State)
}

func TestARemovedFlagComesBackByHand(t *testing.T) {
	removed, err := catalog.OpenFlag("r-0000000001", "Rennes", openedAt).Removed("Broke the rules.", closedAt)
	require.NoError(t, err)
	f := newFixture(t, removed)

	added, err := f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 30})
	require.NoError(t, err)

	assert.Equal(t, catalog.Open, added.State)
	assert.Empty(t, added.Note)
	assert.Len(t, f.outbox.Recorded(), 1)
}

func TestDaysAndCodesAreChecked(t *testing.T) {
	f := newFixture(t, catalog.OpenFlag("r-0000000001", "Rennes", openedAt))

	_, err := f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000001", Days: 0})
	require.ErrorIs(t, err, catalog.ErrInvalidDays)
	_, err = f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "fr", Days: 7})
	require.ErrorIs(t, err, catalog.ErrInvalidFlagID)
	_, err = f.useCase.Execute(t.Context(), add_time_usecase.In{Flag: "r-0000000002", Days: 7})
	require.ErrorIs(t, err, catalog.ErrUnknownFlag)
}
