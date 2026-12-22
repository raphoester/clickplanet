package world_replay

import (
	"context"
	"fmt"
	"math"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/archives/postgres_archived"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/eras"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/postgres_ledger_positions"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// Eras names the eras of the world a window covers.
type Eras interface {
	Covering(ctx context.Context, played clicks.MapID, since, until time.Time) ([]eras.Era, error)
}

// Carries reads the carry-over of a switch of the world's board, from the board before it to the board after it.
type Carries interface {
	Carry(from, to eras.Board) (ledger.Carry, error)
}

func NewPostgresReplay(db cppg.Conn, eras Eras, carries Carries) *PostgresReplay {
	return &PostgresReplay{db: db, eras: eras, carries: carries, turns: semaphore.NewWeighted(1)}
}

// PostgresReplay reads the world's ledger from the blank map before a time: the last reset, or the first event.
type PostgresReplay struct {
	db      cppg.Conn
	eras    Eras
	carries Carries
	turns   *semaphore.Weighted
}

// A replay's budget starts at its turn: the replays ahead of it in line do not spend it.
const replayTimeout = 10 * time.Minute

// Plan is the world's eras from the blank map before a time to the end of a window, oldest first, each later one with
// its carry-over, and the resets from the blank map on.
type Plan struct {
	Eras   []eras.Era
	since  time.Time
	blank  time.Time
	from   ledger.Position
	resets []time.Time
	cuts   []cut
}

// A cut is an era's start, with the carry-over from the board of the era before it.
type cut struct {
	era   eras.Era
	carry ledger.Carry
}

func (q *PostgresReplay) Plan(ctx context.Context, since, until time.Time) (Plan, error) {
	resets, err := q.resets(ctx)
	if err != nil {
		return Plan{}, err
	}
	resets, blank := blankBefore(resets, since)
	archived, err := postgres_archived.Before(ctx, q.db.On(ctx))
	if err != nil {
		return Plan{}, err //nolint:wrapcheck // Before names the read.
	}
	if blank.Before(archived) {
		return Plan{}, fmt.Errorf("%w: the map at %s plays rows from before %s", archives.ErrArchived, since, archived)
	}
	all, err := q.eras.Covering(ctx, clicks.World, blank, until)
	if err != nil {
		return Plan{}, fmt.Errorf("failed to read the world's eras: %w", err)
	}
	if len(all) == 0 {
		return Plan{}, fmt.Errorf("failed to read the world's eras: %w", eras.ErrNoEra)
	}
	cuts, err := q.cutsOf(all)
	if err != nil {
		return Plan{}, err
	}
	from, err := postgres_ledger_positions.From(ctx, q.db.On(ctx), blank)
	if err != nil {
		return Plan{}, err //nolint:wrapcheck // From names the read.
	}
	return Plan{Eras: all, since: since, blank: blank, from: from, resets: resets, cuts: cuts}, nil
}

// Position and time move together. Filtering on both in SQL makes postgres underestimate the rows to
// sort and choose a parallel scan of the entire ledger. Check the exact times in play instead.
const (
	eventColumns = `SELECT position, map, board, kind, tile, country, previous, taken_at, payload, forgotten`
	byPosition   = ` FROM ledger_events WHERE position >= $1 AND position < $2 ORDER BY position`
	events       = eventColumns + byPosition
	withCallers  = eventColumns + `, COALESCE(scope, ''), COALESCE(account::text, '')` + byPosition
)

// Replay plays the plan's events, resets and cuts up to until on replayed, on the stage of its first era, and answers
// the positions of the events it played.
func (q *PostgresReplay) Replay(ctx context.Context, plan Plan, until time.Time, replayed ledger.Replayed) (ledger.Span, error) {
	if err := q.turns.Acquire(ctx, 1); err != nil {
		return ledger.Span{}, fmt.Errorf("stopped waiting for the replays ahead: %w", err)
	}
	defer q.turns.Release(1)
	ctx, cancel := context.WithTimeout(ctx, replayTimeout)
	defer cancel()

	// A revert plans from now to now and reads to the live end. For a history, bound the database
	// read too: closing the rows when Done fires still drains the rest of the result over the wire.
	before := ledger.Position(math.MaxInt64)
	if plan.since.Before(until) {
		end, err := postgres_ledger_positions.Until(ctx, q.db.On(ctx), until)
		if err != nil {
			return ledger.Span{}, err //nolint:wrapcheck // Until names the read.
		}
		before = end
	}
	read, resets, cuts, err := q.play(ctx, replayed, plan, before)
	if err != nil {
		return ledger.Span{}, err
	}
	changesUpTo(replayed, resets, cuts, until)
	return read, nil
}

// play answers the positions of the events it played, and the resets and cuts after the last one.
func (q *PostgresReplay) play(
	ctx context.Context, replayed ledger.Replayed, plan Plan, before ledger.Position,
) (ledger.Span, []time.Time, []cut, error) {
	resets, cuts := plan.resets, plan.cuts
	if plan.from >= before {
		return ledger.Span{}, resets, cuts, nil
	}
	// Scan's destinations escape to the heap. Reuse them for the whole
	// stream. Each reader gets a value, and Scan copies the payload bytes.
	var (
		read     ledger.Span
		position int64
		entry    ledger.Entry
	)
	query := events
	fields := []any{
		&position, &entry.Stage.Map, &entry.Stage.Board, &entry.Kind, &entry.Tile,
		&entry.Country, &entry.Previous, &entry.At, &entry.Payload, &entry.Forgotten,
	}
	switch replayed.(type) {
	case *ledger.History, *erasing:
		// Frames and erasures need the forgotten mark, never the caller behind each click.
	default:
		query = withCallers
		fields = append(fields, &entry.Scope, &entry.Account)
	}
	rows, err := q.db.On(ctx).QueryContext(ctx, query, int64(plan.from), int64(before)) //nolint:gosec // positions fit a bigint.
	if err != nil {
		return ledger.Span{}, nil, nil, fmt.Errorf("failed to read the ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if err := rows.Scan(fields...); err != nil {
			return ledger.Span{}, nil, nil, fmt.Errorf("failed to scan an event: %w", err)
		}
		entry.At = entry.At.UTC()
		if entry.At.Before(plan.blank) {
			continue
		}
		if replayed.Done(entry) {
			break
		}
		resets, cuts = changesUpTo(replayed, resets, cuts, entry.At)
		if err := replayed.Record(entry); err != nil {
			return ledger.Span{}, nil, nil, fmt.Errorf("failed to replay an event: %w", err)
		}
		read = read.Through(ledger.Position(position)) //nolint:gosec // CHECK (position >= 0).
	}
	if err := rows.Err(); err != nil {
		return ledger.Span{}, nil, nil, fmt.Errorf("failed to read the ledger: %w", err)
	}
	return read, resets, cuts, nil
}

func (q *PostgresReplay) cutsOf(all []eras.Era) ([]cut, error) {
	cuts := make([]cut, 0, len(all)-1)
	for i, era := range all[1:] {
		carry, err := q.carries.Carry(all[i].Board, era.Board)
		if err != nil {
			return nil, fmt.Errorf("failed to read the carry-over from %s to %s: %w", all[i].Board.Name, era.Board.Name, err)
		}
		cuts = append(cuts, cut{era: era, carry: carry})
	}
	return cuts, nil
}

// ToNow replays the world's map from its last blank map to now, for a revert: the current season alone.
type ToNow struct {
	replay *PostgresReplay
	clock  cptime.Clock
}

func NewToNow(replay *PostgresReplay, clock cptime.Clock) ToNow {
	return ToNow{replay: replay, clock: clock}
}

// Replay plays the world's ledger on what start makes of the stage of its first era.
func (t ToNow) Replay(ctx context.Context, start func(first clicks.Stage) ledger.Replayed) (ledger.Span, error) {
	now := t.clock.Now()
	plan, err := t.replay.Plan(ctx, now, now)
	if err != nil {
		return ledger.Span{}, err
	}
	return t.replay.Replay(ctx, plan, now, start(plan.Eras[0].Stage()))
}

// changesUpTo plays the resets and the cuts at or before at, in time order, and returns those after it.
func changesUpTo(replayed ledger.Replayed, resets []time.Time, cuts []cut, at time.Time) ([]time.Time, []cut) {
	for {
		reset := len(resets) > 0 && !resets[0].After(at)
		cutting := len(cuts) > 0 && !cuts[0].era.StartedAt.After(at)
		switch {
		case reset && (!cutting || !cuts[0].era.StartedAt.Before(resets[0])):
			replayed.Wipe(resets[0])
			resets = resets[1:]
		case cutting:
			replayed.Cut(cuts[0].era.StartedAt, cuts[0].era.Board.ID, cuts[0].carry)
			cuts = cuts[1:]
		default:
			return resets, cuts
		}
	}
}

// The resets from the last one at or before since, and that one's time; the zero time when none precedes since.
func blankBefore(resets []time.Time, since time.Time) ([]time.Time, time.Time) {
	last := -1
	for i, reset := range resets {
		if !reset.After(since) {
			last = i
		}
	}
	if last < 0 {
		return resets, time.Time{}
	}
	return resets[last:], resets[last]
}

// The map resets leave no event in the ledger.
func (q *PostgresReplay) resets(ctx context.Context) ([]time.Time, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `SELECT at FROM map_resets ORDER BY at`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the map's resets: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var resets []time.Time
	for rows.Next() {
		var at time.Time
		if err := rows.Scan(&at); err != nil {
			return nil, fmt.Errorf("failed to read a reset: %w", err)
		}
		resets = append(resets, at.UTC())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the map's resets: %w", err)
	}
	return resets, nil
}
