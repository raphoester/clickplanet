package archive_ledger_usecase

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
)

type Store interface {
	Bound(ctx context.Context) (ledger.Position, error)
	First(ctx context.Context, before ledger.Position) (ledger.Position, bool, error)
	Holding(ctx context.Context, position ledger.Position) (archives.File, bool, error)
	Keep(ctx context.Context, file archives.File) error
	Dump(ctx context.Context, span ledger.Span, w io.Writer) (int64, error)
	Delete(ctx context.Context, span ledger.Span) error
}

type Bucket interface {
	Write(ctx context.Context, span ledger.Span, rows func(w io.Writer) (int64, error)) (archives.Key, int64, error)
}

type Executor interface {
	Execute(ctx context.Context) (archives.File, bool, error)
}

// Each delete is this many positions, so the map's flush is never held long behind it.
const deleteStep = 10_000

func New(store Store, bucket Bucket, pause time.Duration) *UseCase {
	return &UseCase{store: store, bucket: bucket, pause: pause}
}

// UseCase moves the next file of rows an order asked: the rows on R2 first, kept, then deleted from postgres a step at
// a time. Stopped anywhere, it goes on at the next run: a file kept is deleted, never written again.
type UseCase struct {
	store  Store
	bucket Bucket
	pause  time.Duration
}

var _ Executor = (*UseCase)(nil)

func (u *UseCase) Execute(ctx context.Context) (archives.File, bool, error) {
	bound, err := u.store.Bound(ctx)
	if err != nil {
		return archives.File{}, false, err //nolint:wrapcheck // the store names the read.
	}
	first, left, err := u.store.First(ctx, bound)
	if err != nil || !left {
		return archives.File{}, false, err //nolint:wrapcheck // the store names the read.
	}
	file, kept, err := u.store.Holding(ctx, first)
	if err != nil {
		return archives.File{}, false, err //nolint:wrapcheck // the store names the position.
	}
	if !kept {
		if file, err = u.write(ctx, archives.Next(first, bound)); err != nil {
			return archives.File{}, false, err
		}
	}
	if err := u.delete(ctx, ledger.Span{From: first, Before: file.Span.Before}); err != nil {
		return file, false, err
	}
	return file, true, nil
}

func (u *UseCase) write(ctx context.Context, span ledger.Span) (archives.File, error) {
	key, rows, err := u.bucket.Write(ctx, span, func(w io.Writer) (int64, error) { return u.store.Dump(ctx, span, w) })
	if err != nil {
		return archives.File{}, err //nolint:wrapcheck // the bucket names the span.
	}
	file := archives.File{Span: span, Key: key, Rows: rows}
	return file, u.store.Keep(ctx, file) //nolint:wrapcheck // the store names the span.
}

func (u *UseCase) delete(ctx context.Context, span ledger.Span) error {
	for from := span.From; from < span.Before; from += deleteStep {
		if err := u.store.Delete(ctx, ledger.Span{From: from, Before: min(from+deleteStep, span.Before)}); err != nil {
			return err //nolint:wrapcheck // the store names the span.
		}
		select {
		case <-time.After(u.pause):
		case <-ctx.Done():
			return fmt.Errorf("stopped deleting the rows of positions %d to %d: %w", span.From, span.Before, ctx.Err())
		}
	}
	return nil
}
