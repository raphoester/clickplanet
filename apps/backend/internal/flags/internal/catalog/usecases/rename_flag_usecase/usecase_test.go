package rename_flag_usecase_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/catalog/usecases/rename_flag_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/submissions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpatomic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	openedAt = time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)
	now      = openedAt.Add(time.Hour)
)

type fixture struct {
	store       *catalog.MemoryStore
	submissions *submissions.MemoryStore
	outbox      *cpatomic.FakeOutbox
	useCase     *rename_flag_usecase.UseCase
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	store, submitted, outbox := catalog.NewMemoryStore(), submissions.NewMemoryStore(), &cpatomic.FakeOutbox{}
	require.NoError(t, store.Save(t.Context(),
		catalog.OpenFlag("r-0000000001", "Rennes", openedAt), catalog.OpenFlag("r-0000000002", "Bavaria", openedAt)))
	return fixture{store: store, submissions: submitted, outbox: outbox, useCase: rename_flag_usecase.New(
		cptime.NewFixedClock(now), cpatomic.FakeTransactioner{},
		rename_flag_usecase.Stores{Flags: store, Approvals: submitted}, outbox)}
}

func TestAFlagRenamedIsKeptUnderItsNewNameAndTold(t *testing.T) {
	f := newFixture(t)

	renamed, err := f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: " Roazhon "})
	require.NoError(t, err)

	assert.Equal(t, catalog.Name("Roazhon"), renamed.Name)
	kept, err := f.store.Flag(t.Context(), "r-0000000001")
	require.NoError(t, err)
	assert.Equal(t, renamed, kept.TakeSnapshot())
	require.Len(t, f.outbox.Recorded(), 1)
	assert.True(t, proto.Equal(&flagsv1.FlagRenamed{Flag: "r-0000000001", Name: "Roazhon", RenamedAt: timestamppb.New(now)},
		f.outbox.Recorded()[0]), "%v", f.outbox.Recorded()[0])
}

func TestAFlagTakesNoNameAnotherFlagHas(t *testing.T) {
	f := newFixture(t)

	_, err := f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: "bavaria"})
	require.ErrorIs(t, err, catalog.ErrNameTaken)
	_, err = f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: "Germany"})
	require.ErrorIs(t, err, catalog.ErrNameTaken, "a flag the game ships with")
	_, err = f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: "RENNES"})
	require.NoError(t, err, "its own name in another case")
	assert.Len(t, f.outbox.Recorded(), 1)
}

func TestOnlyAFlagOpenedSinceTheGameShippedIsRenamed(t *testing.T) {
	f := newFixture(t)

	_, err := f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000009", Name: "Savoy"})
	require.ErrorIs(t, err, catalog.ErrUnknownFlag)
	_, err = f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "fr", Name: "Savoy"})
	require.ErrorIs(t, err, catalog.ErrInvalidFlagID)
	_, err = f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: " "})
	require.ErrorIs(t, err, catalog.ErrInvalidName)
	assert.Empty(t, f.outbox.Recorded())
}

func TestAFlagTakesNoNameAnApprovedSubmissionHolds(t *testing.T) {
	f := newFixture(t)
	approved := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.TestHolder, openedAt)
	approved.Name, approved.State, approved.Held = "Kurdistan", submissions.Approved, false
	f.submissions.Seed(approved)

	_, err := f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: "kurdistan"})

	require.ErrorIs(t, err, catalog.ErrNameTaken, "its founder's payment opens it")
	assert.Equal(t, []catalog.Name{"kurdistan"}, f.store.Locked(), "locked before the names were read")
	assert.Empty(t, f.outbox.Recorded())
}

func TestAFlagTakesTheNameOfAnApprovalSevenDaysOld(t *testing.T) {
	f := newFixture(t)
	approved := submissions.TestWaiting(submissions.SubmissionID{15: 1}, catalog.TestHolder, now.AddDate(0, 0, -8))
	approved.Name, approved.State, approved.Held, approved.DecidedAt = "Kurdistan", submissions.Approved, false,
		now.Add(-7*24*time.Hour)
	f.submissions.Seed(approved)

	renamed, err := f.useCase.Execute(t.Context(), rename_flag_usecase.In{Flag: "r-0000000001", Name: "Kurdistan"})

	require.NoError(t, err, "its hold on the name ended")
	assert.Equal(t, catalog.Name("Kurdistan"), renamed.Name)
}
