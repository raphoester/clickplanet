package archive_ledger_usecase_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/usecases/archive_ledger_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

type store struct {
	bound ledger.Position
	rows  map[ledger.Position]string
	files []archives.File
}

func (s *store) Bound(context.Context) (ledger.Position, error) { return s.bound, nil }

func (s *store) First(_ context.Context, before ledger.Position) (ledger.Position, bool, error) {
	var left []ledger.Position
	for position := range s.rows {
		if position < before {
			left = append(left, position)
		}
	}
	if len(left) == 0 {
		return 0, false, nil
	}
	return slices.Min(left), true, nil
}

func (s *store) Holding(_ context.Context, position ledger.Position) (archives.File, bool, error) {
	for _, file := range s.files {
		if file.Span.Holds(position) {
			return file, true, nil
		}
	}
	return archives.File{}, false, nil
}

func (s *store) Keep(_ context.Context, file archives.File) error {
	s.files = append(s.files, file)
	return nil
}

func (s *store) Dump(_ context.Context, span ledger.Span, w io.Writer) (int64, error) {
	var dumped int64
	for _, position := range slices.Sorted(maps.Keys(s.rows)) {
		if span.Holds(position) {
			if _, err := fmt.Fprintln(w, s.rows[position]); err != nil {
				return dumped, fmt.Errorf("failed to write a row: %w", err)
			}
			dumped++
		}
	}
	return dumped, nil
}

func (s *store) Delete(_ context.Context, span ledger.Span) error {
	for position := range s.rows {
		if span.Holds(position) {
			delete(s.rows, position)
		}
	}
	return nil
}

type bucket struct {
	written map[archives.Key]string
	failing error
}

func (b *bucket) Write(
	_ context.Context, span ledger.Span, rows func(w io.Writer) (int64, error),
) (archives.Key, int64, error) {
	if b.failing != nil {
		return "", 0, b.failing
	}
	var file stringWriter
	written, err := rows(&file)
	if err != nil {
		return "", 0, err
	}
	key := archives.Key(fmt.Sprintf("%d-%d", span.From, span.Before))
	b.written[key] = string(file)
	return key, written, nil
}

type stringWriter string

func (w *stringWriter) Write(p []byte) (int, error) {
	*w += stringWriter(p)
	return len(p), nil
}

func setup(bound ledger.Position, positions ...ledger.Position) (*archive_ledger_usecase.UseCase, *store, *bucket) {
	rows := map[ledger.Position]string{}
	for _, position := range positions {
		rows[position] = fmt.Sprintf(`{"position": %d}`, position)
	}
	kept, written := &store{bound: bound, rows: rows}, &bucket{written: map[archives.Key]string{}}
	return archive_ledger_usecase.New(kept, written, 0), kept, written
}

func moveAll(t *testing.T, useCase *archive_ledger_usecase.UseCase) []archives.File {
	t.Helper()
	var moved []archives.File
	for {
		file, ok, err := useCase.Execute(t.Context())
		require.NoError(t, err)
		if !ok {
			return moved
		}
		moved = append(moved, file)
	}
}

func TestEveryRowBeforeTheBoundMovesAFileAtATimeAndNoneAfterIt(t *testing.T) {
	useCase, kept, written := setup(450_002, 0, 1, 250_000, 450_001, 450_002, 450_003)

	moved := moveAll(t, useCase)

	assert.Equal(t, []archives.File{
		{Span: ledger.Span{From: 0, Before: 200_000}, Key: "0-200000", Rows: 2},
		{Span: ledger.Span{From: 250_000, Before: 450_000}, Key: "250000-450000", Rows: 1},
		{Span: ledger.Span{From: 450_001, Before: 450_002}, Key: "450001-450002", Rows: 1},
	}, moved)
	assert.Equal(t, moved, kept.files)
	assert.Equal(t, "{\"position\": 0}\n{\"position\": 1}\n", written.written["0-200000"])
	assert.Equal(t, []ledger.Position{450_002, 450_003}, slices.Sorted(maps.Keys(kept.rows)))
}

func TestAFileKeptBeforeAStopIsDeletedAndNotWrittenAgain(t *testing.T) {
	useCase, kept, written := setup(10, 3, 4, 9)
	kept.files = []archives.File{{Span: ledger.Span{From: 0, Before: 10}, Key: "kept", Rows: 4}}

	moved := moveAll(t, useCase)

	assert.Equal(t, []archives.File{{Span: ledger.Span{From: 0, Before: 10}, Key: "kept", Rows: 4}}, moved)
	assert.Empty(t, written.written, "its rows were on R2 before the first delete")
	assert.Empty(t, kept.rows)
}

func TestNoOrderMovesNothing(t *testing.T) {
	useCase, kept, written := setup(0, 0, 1, 2)

	moved := moveAll(t, useCase)

	assert.Empty(t, moved)
	assert.Empty(t, written.written)
	assert.Len(t, kept.rows, 3)
}

func TestAFileR2DidNotTakeKeepsEveryRowAndIsWrittenAtTheNextRun(t *testing.T) {
	useCase, kept, written := setup(3, 0, 1, 2)
	written.failing = errors.New("R2 timed out")

	_, ok, err := useCase.Execute(t.Context())
	require.ErrorIs(t, err, written.failing)
	assert.False(t, ok)
	assert.Len(t, kept.rows, 3)
	assert.Empty(t, kept.files)

	written.failing = nil
	assert.Len(t, moveAll(t, useCase), 1)
	assert.Empty(t, kept.rows)
}
