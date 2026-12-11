package picture_query_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/get_call_picture_handler/picture_query"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/postgres_call_store"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/migrations"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg/cppgtest"
)

var at = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestAPicturesBytesAreReadAtItsPlace(t *testing.T) {
	db := cppgtest.StartServer(t).OpenSchema(t, "arbitration", migrations.FS)
	store := postgres_call_store.New(db)
	kept, err := calls.TestCall(calls.CallID{15: 1}, calls.FlagSubmission, "sub-1", at).Restore()
	require.NoError(t, err)
	erased, err := calls.TestCall(calls.CallID{15: 2}, calls.FlagSubmission, "sub-2", at).Restore()
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), kept, erased.Erased(at)))
	query := picture_query.NewPostgresQuery(db)

	picture, err := query.Picture(t.Context(), uuid.UUID{15: 1}, 1)
	require.NoError(t, err)
	assert.Equal(t, "image/png", picture.GetMediaType())
	assert.Equal(t, []byte("png"), picture.GetData())

	for _, position := range []int{0, 2, 3} {
		_, err = query.Picture(t.Context(), uuid.UUID{15: 1}, position)
		require.ErrorIs(t, err, picture_query.ErrNoPicture, "a text, a link and past the end are no picture")
	}
	_, err = query.Picture(t.Context(), uuid.UUID{15: 2}, 1)
	require.ErrorIs(t, err, picture_query.ErrErased)
	_, err = query.Picture(t.Context(), uuid.UUID{15: 9}, 1)
	require.ErrorIs(t, err, picture_query.ErrUnknownCall)
}
