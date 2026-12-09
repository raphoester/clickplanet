package push_asks_query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/authv1controller/count_push_asks_handler/push_asks_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/auth/internal/pushasks/postgres_ask_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestRunSuite(t *testing.T) {
	suite.Run(t, new(testSuite))
}

type testSuite struct {
	suite.Suite

	db    *cppg.Postgres
	store *postgres_ask_store.Store
	next  byte
}

var labDay = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "auth", migrations.FS)
	s.store = postgres_ask_store.New(s.db)
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
}

func (s *testSuite) take(account byte, step pushasks.Step, device pushasks.Device, at time.Time) pushasks.Ask {
	return s.takeIn(false, account, step, device, at)
}

func (s *testSuite) takeIn(reask bool, account byte, step pushasks.Step, device pushasks.Device, at time.Time) pushasks.Ask {
	s.next++
	ask, err := pushasks.Snapshot{
		ID: pushasks.AskID{15: s.next}, Account: pushasks.AccountID{15: account}, Step: step, Device: device, Reask: reask,
		At: at,
	}.Restore()
	s.Require().NoError(err)
	s.Require().NoError(s.store.Save(s.T().Context(), ask))
	return ask
}

func (s *testSuite) counts(since, until time.Time) *authv1.CountPushAsksResponse {
	counted, err := push_asks_query.NewPostgresQuery(s.db).Counts(s.T().Context(), since, until)
	s.Require().NoError(err)
	return counted
}

func count(step authv1.PushAskStep, device authv1.Device, accounts uint32) *authv1.PushAskCount {
	return &authv1.PushAskCount{Step: step, Device: device, Accounts: accounts}
}

func (s *testSuite) TestEachStepCountsItsAccountsByDevice() {
	s.take(1, pushasks.StepShown, pushasks.DeviceAndroid, labDay)
	s.take(1, pushasks.StepShown, pushasks.DeviceAndroid, labDay.Add(24*time.Hour))
	s.take(1, pushasks.StepYes, pushasks.DeviceAndroid, labDay.Add(24*time.Hour))
	s.take(2, pushasks.StepShown, pushasks.DeviceAndroid, labDay)
	s.take(2, pushasks.StepNo, pushasks.DeviceAndroid, labDay)
	s.take(3, pushasks.StepShown, pushasks.DeviceDesktop, labDay)
	s.take(3, pushasks.StepShown, pushasks.DeviceIPhone, labDay.Add(24*time.Hour))

	counted := s.counts(time.Time{}, time.Time{})

	s.True(proto.Equal(&authv1.CountPushAsksResponse{Counts: []*authv1.PushAskCount{
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_ANDROID, 2),
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_IPHONE, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_DESKTOP, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_YES, authv1.Device_DEVICE_ANDROID, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_NO, authv1.Device_DEVICE_ANDROID, 1),
	}}, counted), counted)
}

func (s *testSuite) TestTheBrowsersAnswersCountAndTheReaskApart() {
	s.take(1, pushasks.StepShown, pushasks.DeviceAndroid, labDay)
	s.take(1, pushasks.StepYes, pushasks.DeviceAndroid, labDay)
	s.takeIn(true, 1, pushasks.StepShown, pushasks.DeviceAndroid, labDay.Add(24*time.Hour))
	s.takeIn(true, 1, pushasks.StepYes, pushasks.DeviceAndroid, labDay.Add(24*time.Hour))
	s.takeIn(true, 1, pushasks.StepGranted, pushasks.DeviceAndroid, labDay.Add(24*time.Hour))
	s.take(2, pushasks.StepShown, pushasks.DeviceIPhone, labDay)
	s.take(2, pushasks.StepYes, pushasks.DeviceIPhone, labDay)
	s.take(2, pushasks.StepDenied, pushasks.DeviceIPhone, labDay)

	counted := s.counts(time.Time{}, time.Time{})

	reask := func(step authv1.PushAskStep) *authv1.PushAskCount {
		return &authv1.PushAskCount{Step: step, Device: authv1.Device_DEVICE_ANDROID, Accounts: 1, Reask: true}
	}
	s.True(proto.Equal(&authv1.CountPushAsksResponse{Counts: []*authv1.PushAskCount{
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_ANDROID, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_IPHONE, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_YES, authv1.Device_DEVICE_ANDROID, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_YES, authv1.Device_DEVICE_IPHONE, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_DENIED, authv1.Device_DEVICE_IPHONE, 1),
		reask(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN),
		reask(authv1.PushAskStep_PUSH_ASK_STEP_YES),
		reask(authv1.PushAskStep_PUSH_ASK_STEP_GRANTED),
	}}, counted), counted)
}

func (s *testSuite) TestOnlyTheStepsTakenInTheWindowCount() {
	s.take(1, pushasks.StepShown, pushasks.DeviceOther, labDay.Add(-time.Minute))
	s.take(2, pushasks.StepShown, pushasks.DeviceOther, labDay)
	s.take(3, pushasks.StepShown, pushasks.DeviceOther, labDay.Add(48*time.Hour))

	counted := s.counts(labDay, labDay.Add(48*time.Hour))

	s.True(proto.Equal(&authv1.CountPushAsksResponse{Counts: []*authv1.PushAskCount{
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_OTHER, 1),
	}}, counted), counted)
}

func (s *testSuite) TestADeletedAccountsStepsStillCount() {
	shown := s.take(1, pushasks.StepShown, pushasks.DeviceAndroid, labDay)
	yes := s.take(1, pushasks.StepYes, pushasks.DeviceAndroid, labDay)
	s.Require().NoError(s.store.Save(s.T().Context(), pushasks.AllAnonymized([]pushasks.Ask{shown, yes})...))

	counted := s.counts(time.Time{}, time.Time{})

	s.True(proto.Equal(&authv1.CountPushAsksResponse{Counts: []*authv1.PushAskCount{
		count(authv1.PushAskStep_PUSH_ASK_STEP_SHOWN, authv1.Device_DEVICE_ANDROID, 1),
		count(authv1.PushAskStep_PUSH_ASK_STEP_YES, authv1.Device_DEVICE_ANDROID, 1),
	}}, counted), counted)
}

func (s *testSuite) TestNoStepIsNoCount() {
	s.Empty(s.counts(time.Time{}, time.Time{}).GetCounts())
}

func (s *testSuite) TestADeviceThisBuildDoesNotKnowRefusesTheRead() {
	ctx := s.T().Context()
	_, err := s.db.On(ctx).ExecContext(ctx, `ALTER TYPE device ADD VALUE IF NOT EXISTS 'watch'`)
	s.Require().NoError(err)
	_, err = s.db.On(ctx).ExecContext(ctx,
		`INSERT INTO push_asks (id, step, device, taken_at) VALUES (gen_random_uuid(), 'shown', 'watch', now())`)
	s.Require().NoError(err)

	_, err = push_asks_query.NewPostgresQuery(s.db).Counts(ctx, time.Time{}, time.Time{})

	s.Require().ErrorIs(err, push_asks_query.ErrUnknownDevice)
}
