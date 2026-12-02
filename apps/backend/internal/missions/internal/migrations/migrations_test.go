package migrations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	missionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/missions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/missions/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpoutbox"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

func TestTheOutboxKeepsEveryMessageMissionsSends(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "missions", migrations.FS)

	require.NoError(t, db.InTx(t.Context(), func(ctx context.Context) error {
		return cpoutbox.New(db).Record(ctx, &missionsv1.MissionsPaid{}, &missionsv1.MissionsDone{})
	}))
}
