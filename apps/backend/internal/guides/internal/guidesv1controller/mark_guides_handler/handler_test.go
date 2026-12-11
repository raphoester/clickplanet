package mark_guides_handler_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	guidesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/guides/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/guidesv1controller/mark_guides_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/guides/internal/marks"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpctx"
)

type stubProjection struct {
	kept []marks.Mark
	by   []marks.AccountID
}

func (s *stubProjection) Keep(_ context.Context, account marks.AccountID, given []marks.Mark) error {
	s.by = append(s.by, account)
	s.kept = append(s.kept, given...)
	return nil
}

var (
	ada    = marks.AccountID{15: 1}
	monday = time.Date(2026, 9, 14, 20, 0, 0, 0, time.UTC)
)

func markGuides(ctx context.Context, projection *stubProjection, given ...*guidesv1.Mark) error {
	_, err := mark_guides_handler.New(projection).MarkGuides(ctx, connect.NewRequest(&guidesv1.MarkGuidesRequest{Marks: given}))
	return err //nolint:wrapcheck // the test reads the handler's own error.
}

func asAda(t *testing.T) context.Context {
	t.Helper()
	return cpctx.AddAccountToContext(t.Context(), ada.String())
}

func TestTheCallersMarksAreKept(t *testing.T) {
	projection := &stubProjection{}

	err := markGuides(asAda(t), projection,
		&guidesv1.Mark{Guide: guidesv1.Guide_GUIDE_FORTIFY, Key: "seen", AtUnixMs: monday.UnixMilli()},
		&guidesv1.Mark{Guide: guidesv1.Guide_GUIDE_FLAG_ROW, Key: "fr", AtUnixMs: monday.UnixMilli()},
	)

	require.NoError(t, err)
	assert.Equal(t, []marks.AccountID{ada}, projection.by)
	assert.Equal(t, []marks.Mark{
		{Guide: marks.Fortify, Key: "seen", At: monday},
		{Guide: marks.FlagRow, Key: "fr", At: monday},
	}, projection.kept)
}

func TestNoCallerKeepsNothing(t *testing.T) {
	projection := &stubProjection{}

	err := markGuides(t.Context(), projection,
		&guidesv1.Mark{Guide: guidesv1.Guide_GUIDE_FORTIFY, Key: "seen", AtUnixMs: monday.UnixMilli()})

	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	assert.Empty(t, projection.by)
}

func TestABadMarkRefusesTheWholeCall(t *testing.T) {
	good := &guidesv1.Mark{Guide: guidesv1.Guide_GUIDE_FORTIFY, Key: "seen", AtUnixMs: monday.UnixMilli()}
	for name, bad := range map[string]*guidesv1.Mark{
		"unspecified guide": {Guide: guidesv1.Guide_GUIDE_UNSPECIFIED, Key: "seen", AtUnixMs: monday.UnixMilli()},
		"unknown guide":     {Guide: guidesv1.Guide(999), Key: "seen", AtUnixMs: monday.UnixMilli()},
		"empty key":         {Guide: guidesv1.Guide_GUIDE_FORTIFY, AtUnixMs: monday.UnixMilli()},
		"long key":          {Guide: guidesv1.Guide_GUIDE_FORTIFY, Key: strings.Repeat("k", 201), AtUnixMs: monday.UnixMilli()},
		"no time":           {Guide: guidesv1.Guide_GUIDE_FORTIFY, Key: "seen"},
	} {
		projection := &stubProjection{}

		err := markGuides(asAda(t), projection, good, bad)

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		assert.Empty(t, projection.by, name)
	}
}

func TestTooManyMarksAreRefused(t *testing.T) {
	projection := &stubProjection{}
	given := make([]*guidesv1.Mark, marks.MaxMarks+1)
	for i := range given {
		given[i] = &guidesv1.Mark{Guide: guidesv1.Guide_GUIDE_CLIP, Key: "post", AtUnixMs: monday.UnixMilli()}
	}

	err := markGuides(asAda(t), projection, given...)

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.ErrorIs(t, err, marks.ErrTooManyMarks)
	assert.Empty(t, projection.by)
}
