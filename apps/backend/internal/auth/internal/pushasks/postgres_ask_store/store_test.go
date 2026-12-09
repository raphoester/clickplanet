package postgres_ask_store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"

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
	pushasks.StoreContractSuite

	db *cppg.Postgres
}

func (s *testSuite) SetupSuite() {
	s.db = cppgtest.StartServer(s.T()).OpenSchema(s.T(), "auth", migrations.FS)
	store := postgres_ask_store.New(s.db)
	s.NewStore = func() pushasks.Store { return store }
	s.Kept = func(pushasks.Store) []pushasks.Snapshot { return s.kept() }
}

func (s *testSuite) SetupTest() {
	s.Require().NoError(s.db.Purge(s.T().Context()))
	s.StoreContractSuite.SetupTest()
}

func (s *testSuite) kept() []pushasks.Snapshot {
	rows, err := s.db.On(s.T().Context()).QueryContext(s.T().Context(),
		`SELECT id, account_id, step, device, reask, taken_at FROM push_asks ORDER BY taken_at, id`)
	s.Require().NoError(err)
	defer func() { _ = rows.Close() }()

	var kept []pushasks.Snapshot
	for rows.Next() {
		var (
			id      uuid.UUID
			account uuid.NullUUID
			step    string
			device  string
			reask   bool
			at      time.Time
		)
		s.Require().NoError(rows.Scan(&id, &account, &step, &device, &reask, &at))
		kept = append(kept, pushasks.Snapshot{
			ID: pushasks.AskID(id), Account: pushasks.AccountID(account.UUID), Step: pushasks.Step(step),
			Device: pushasks.Device(device), Reask: reask, At: at,
		})
	}
	s.Require().NoError(rows.Err())
	return kept
}

func (s *testSuite) TestAnAnonymizedStepIsStoredWithNoAccount() {
	ask, err := pushasks.Snapshot{
		ID: pushasks.AskID{15: 1}, Step: pushasks.StepYes, Device: pushasks.DeviceAndroid, At: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
	}.Restore()
	s.Require().NoError(err)
	s.Require().NoError(postgres_ask_store.New(s.db).Save(s.T().Context(), ask))

	var account uuid.NullUUID
	s.Require().NoError(s.db.On(s.T().Context()).QueryRowContext(s.T().Context(), `SELECT account_id FROM push_asks`).Scan(&account))
	s.False(account.Valid)
}

func (s *testSuite) TestADeviceTheTypeDoesNotHoldIsRefused() {
	_, err := s.db.On(s.T().Context()).ExecContext(s.T().Context(),
		`INSERT INTO push_asks (id, step, device, taken_at) VALUES ($1, 'shown', 'ipad', now())`, uuid.UUID{15: 2})

	s.Error(err)
}
