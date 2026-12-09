//go:build testing

package pushasks

import (
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Store
	// Every step the store keeps, oldest first.
	Kept func(store Store) []Snapshot

	store Store
}

var contractStart = time.Date(2026, 12, 4, 12, 0, 0, 123_456_000, time.UTC)

var (
	contractAda = AccountID{15: 1}
	contractBob = AccountID{15: 2}
)

func contractID(name string) AskID {
	return AskID(uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)))
}

func (s *StoreContractSuite) SetupTest() {
	s.store = s.NewStore()
}

func (s *StoreContractSuite) save(snapshots ...Snapshot) {
	saved := make([]Ask, 0, len(snapshots))
	for _, snapshot := range snapshots {
		ask, err := snapshot.Restore()
		s.Require().NoError(err)
		saved = append(saved, ask)
	}
	s.Require().NoError(s.store.Save(s.T().Context(), saved...))
}

func (s *StoreContractSuite) same(want []Snapshot, got []Snapshot) {
	s.Require().Len(got, len(want))
	for i := range want {
		s.True(want[i].At.Equal(got[i].At), "taken at %s, read %s", want[i].At, got[i].At)
		got[i].At = want[i].At
		s.Equal(want[i], got[i])
	}
}

func snapshotsOf(found Asked) []Snapshot {
	snapshots := make([]Snapshot, 0, len(found))
	for _, ask := range found {
		snapshots = append(snapshots, ask.TakeSnapshot())
	}
	return snapshots
}

func (s *StoreContractSuite) TestNothingIsKeptAtFirst() {
	s.Empty(s.Kept(s.store))
}

func (s *StoreContractSuite) TestEveryStepAndDeviceIsKeptAsItWas() {
	shown := Snapshot{ID: contractID("shown"), Account: contractAda, Step: StepShown, Device: DeviceAndroid, At: contractStart}
	yes := Snapshot{ID: contractID("yes"), Account: contractAda, Step: StepYes, Device: DeviceIPhone, At: contractStart.Add(time.Second)}
	no := Snapshot{ID: contractID("no"), Account: contractBob, Step: StepNo, Device: DeviceDesktop, At: contractStart.Add(2 * time.Second)}
	other := Snapshot{ID: contractID("other"), Account: contractBob, Step: StepShown, Device: DeviceOther, At: contractStart.Add(3 * time.Second)}
	reshown := Snapshot{ID: contractID("reshown"), Account: contractAda, Step: StepShown, Device: DeviceAndroid, Reask: true, At: contractStart.Add(4 * time.Second)}
	granted := Snapshot{ID: contractID("granted"), Account: contractAda, Step: StepGranted, Device: DeviceAndroid, Reask: true, At: contractStart.Add(5 * time.Second)}
	denied := Snapshot{ID: contractID("denied"), Account: contractBob, Step: StepDenied, Device: DeviceDesktop, At: contractStart.Add(6 * time.Second)}

	s.save(shown, yes, no, other, reshown, granted, denied)

	s.same([]Snapshot{shown, yes, no, other, reshown, granted, denied}, s.Kept(s.store))
}

func (s *StoreContractSuite) TestAStepSavedAgainReplacesItself() {
	ask := Snapshot{ID: contractID("once"), Account: contractAda, Step: StepShown, Device: DeviceAndroid, At: contractStart}
	s.save(ask)

	anonymized := ask
	anonymized.Account = AccountID{}
	s.save(anonymized)

	s.same([]Snapshot{anonymized}, s.Kept(s.store))
}

func (s *StoreContractSuite) TestTheStepsOfAnAccountAreFoundOldestFirst() {
	later := Snapshot{ID: contractID("later"), Account: contractAda, Step: StepNo, Device: DeviceAndroid, At: contractStart.Add(time.Hour)}
	first := Snapshot{ID: contractID("first"), Account: contractAda, Step: StepShown, Device: DeviceAndroid, At: contractStart}
	other := Snapshot{ID: contractID("other"), Account: contractBob, Step: StepShown, Device: DeviceAndroid, At: contractStart}
	s.save(later, first, other)

	found, err := s.store.Of(s.T().Context(), contractAda)

	s.Require().NoError(err)
	s.same([]Snapshot{first, later}, snapshotsOf(found))
}

func (s *StoreContractSuite) TestAnAnonymizedStepNamesNobody() {
	s.save(Snapshot{ID: contractID("gone"), Step: StepYes, Device: DeviceAndroid, At: contractStart})

	found, err := s.store.Of(s.T().Context(), AccountID{})

	s.Require().NoError(err)
	s.Empty(found)
}
