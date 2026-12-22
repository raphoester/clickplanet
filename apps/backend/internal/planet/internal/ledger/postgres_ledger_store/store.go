package postgres_ledger_store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger/inmemory_ledger_storage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ inmemory_ledger_storage.Persistence = (*Store)(nil)

func (s *Store) Load(ctx context.Context, visit func(inmemory_ledger_storage.Stored)) (inmemory_ledger_storage.Marks, error) {
	marks := inmemory_ledger_storage.Marks{Forgotten: map[ledger.Caller]ledger.Span{}}

	head, err := storedHead(ctx, s.db.On(ctx))
	if err != nil {
		return marks, err
	}
	marks.Head = ledger.Position(head) //nolint:gosec // CHECK (head >= 0).

	if err := s.loadEvents(ctx, head, visit); err != nil {
		return marks, err
	}

	if err := s.loadForgotten(ctx, `SELECT scope, from_position, before_position FROM ledger_forgotten`, marks.Forgotten,
		func(scope string) ledger.Caller { return ledger.Caller{Scope: scope} }); err != nil {
		return marks, err
	}

	if err := s.loadForgotten(ctx, `SELECT account::text, from_position, before_position FROM ledger_forgotten_accounts`, marks.Forgotten,
		func(account string) ledger.Caller { return ledger.Caller{Account: account} }); err != nil {
		return marks, err
	}

	return marks, nil
}

func (s *Store) loadForgotten(
	ctx context.Context,
	query string,
	forgotten map[ledger.Caller]ledger.Span,
	callerOf func(string) ledger.Caller,
) error {
	rows, err := s.db.On(ctx).QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to read forgotten callers: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			key          string
			from, before int64
		)
		if err := rows.Scan(&key, &from, &before); err != nil {
			return fmt.Errorf("failed to scan a forgotten caller: %w", err)
		}
		forgotten[callerOf(key)] = ledger.Span{
			From:   ledger.Position(from),   //nolint:gosec // CHECK (from_position >= 0).
			Before: ledger.Position(before), //nolint:gosec // CHECK (before_position >= 0).
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read forgotten callers: %w", err)
	}

	return nil
}

func storedHead(ctx context.Context, db cppg.Querier) (int64, error) {
	var head int64
	err := db.QueryRowContext(ctx, `SELECT head FROM ledger_head`).Scan(&head)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("failed to read the ledger head: %w", err)
	}
	return head, nil
}

func (s *Store) Relayed(ctx context.Context) (ledger.Position, error) {
	var position int64
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT position FROM ledger_relayed`).Scan(&position)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("failed to read how far the ledger was told: %w", err)
	}
	return ledger.Position(position), nil //nolint:gosec // CHECK (position >= 0).
}

func (s *Store) SaveRelayed(ctx context.Context, position ledger.Position) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO ledger_relayed (position) VALUES ($1)
		ON CONFLICT (singleton) DO UPDATE SET position = excluded.position
	`, int64(position)); err != nil { //nolint:gosec // a ledger position fits in int64.
		return fmt.Errorf("failed to save how far the ledger was told: %w", err)
	}
	return nil
}

func (s *Store) Untold(ctx context.Context, most int, see func(ledger.Position, ledger.Entry)) error {
	// An account revert can reach behind the head, and the head can pass a queued event.
	// These events still need delivery after retention clears their scopes.
	// Tell the original event, as it was before the revert.
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT events.position, events.map, events.board, events.kind, events.tile, COALESCE(events.scope, ''),
			events.account::text, events.country, events.previous, events.taken_at, events.payload, false
		FROM ledger_forgotten_untold untold JOIN ledger_events events ON events.position = untold.position
		ORDER BY untold.position
		LIMIT $1
	`, most)
	if err != nil {
		return fmt.Errorf("failed to read the forgotten events not told: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		position, entry, err := entryOf(rows)
		if err != nil {
			return err
		}
		see(position, entry)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the forgotten events not told: %w", err)
	}
	return nil
}

func (s *Store) Told(ctx context.Context, positions []ledger.Position) error {
	told := make([]int64, len(positions))
	for i, position := range positions {
		told[i] = int64(position) //nolint:gosec // a position fits a bigint.
	}
	if _, err := s.db.On(ctx).ExecContext(ctx,
		`DELETE FROM ledger_forgotten_untold WHERE position = ANY($1::bigint[])`, pq.Array(told),
	); err != nil {
		return fmt.Errorf("failed to mark the forgotten events told: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func entryOf(row scanner) (ledger.Position, ledger.Entry, error) {
	var (
		position int64
		entry    ledger.Entry
		account  sql.NullString
	)
	if err := row.Scan(&position, &entry.Stage.Map, &entry.Stage.Board, &entry.Kind, &entry.Tile, &entry.Scope, &account,
		&entry.Country, &entry.Previous, &entry.At, &entry.Payload, &entry.Forgotten); err != nil {
		return 0, ledger.Entry{}, fmt.Errorf("failed to scan an event: %w", err)
	}
	entry.Account = account.String
	entry.At = entry.At.UTC()
	return ledger.Position(position), entry, nil //nolint:gosec // CHECK (position >= 0).
}

func (s *Store) loadEvents(ctx context.Context, head int64, visit func(inmemory_ledger_storage.Stored)) error {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT position, map, board, kind, tile, scope, account::text, country, previous, taken_at, payload, forgotten
		FROM ledger_events
		WHERE position >= $1
		ORDER BY position
	`, head)
	if err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		position, entry, err := entryOf(rows)
		if err != nil {
			return err
		}
		visit(inmemory_ledger_storage.Stored{Position: position, Entry: entry})
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to read the ledger: %w", err)
	}

	return nil
}

func (s *Store) Save(ctx context.Context, changes inmemory_ledger_storage.Changes) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		head := int64(changes.Marks.Head) //nolint:gosec // a position fits a bigint.

		kept, err := storedHead(ctx, tx)
		if err != nil {
			return err
		}

		// Rows at or past From come from a flush whose commit answer was lost.
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM ledger_events WHERE position >= $1`,
			int64(changes.From), //nolint:gosec // a position fits a bigint.
		); err != nil {
			return fmt.Errorf("failed to delete events: %w", err)
		}

		if err := copyEvents(ctx, tx, changes); err != nil {
			return err
		}

		if head > kept {
			if _, err := tx.ExecContext(ctx,
				`UPDATE ledger_events SET scope = NULL WHERE position >= $1 AND position < $2`, kept, head,
			); err != nil {
				return fmt.Errorf("failed to blank the scopes behind the head: %w", err)
			}
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ledger_head (head) VALUES ($1)
			ON CONFLICT (singleton) DO UPDATE SET head = EXCLUDED.head
		`, head); err != nil {
			return fmt.Errorf("failed to write the ledger head: %w", err)
		}

		return saveForgotten(ctx, tx, changes.Marks, head)
	})
}

func (s *Store) AnonymizeTakes(ctx context.Context, account ledger.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx,
		`UPDATE ledger_events SET account = NULL WHERE account = $1`, uuid.UUID(account),
	); err != nil {
		return fmt.Errorf("failed to anonymize an account's takes: %w", err)
	}
	return nil
}

func copyEvents(ctx context.Context, tx cppg.Querier, changes inmemory_ledger_storage.Changes) error {
	stmt, err := tx.PrepareContext(ctx, pq.CopyIn("ledger_events",
		"position", "map", "board", "kind", "tile", "scope", "account", "country", "previous", "taken_at", "payload"))
	if err != nil {
		return fmt.Errorf("failed to start copying events: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for stored := range changes.Entries {
		entry := stored.Entry
		if _, err := stmt.ExecContext(ctx,
			int64(stored.Position), //nolint:gosec // a position fits a bigint.
			string(entry.Stage.Map),
			int64(entry.Stage.Board),
			entry.Kind,
			int64(entry.Tile),
			entry.Scope,
			nullIfEmpty(entry.Account),
			entry.Country,
			entry.Previous,
			entry.At,
			jsonOrNull(entry.Payload),
		); err != nil {
			return fmt.Errorf("failed to copy an event: %w", err)
		}
	}

	if _, err := stmt.ExecContext(ctx); err != nil {
		return fmt.Errorf("failed to copy events: %w", err)
	}

	return nil
}

const forgetScopesEvents = `
	WITH forgotten AS (
		UPDATE ledger_events SET forgotten = true
		FROM unnest($1::text[], $2::bigint[], $3::bigint[]) AS mark (scope, from_position, before_position)
		WHERE ledger_events.scope = mark.scope
			AND ledger_events.position >= $4 AND ledger_events.position >= mark.from_position
			AND ledger_events.position < mark.before_position
			AND NOT ledger_events.forgotten
		RETURNING ledger_events.position
	)
	INSERT INTO ledger_forgotten_untold (position) SELECT position FROM forgotten ON CONFLICT DO NOTHING
`

const forgetAccountsEvents = `
	WITH forgotten AS (
		UPDATE ledger_events SET forgotten = true
		FROM unnest($1::uuid[], $2::bigint[], $3::bigint[]) AS mark (account, from_position, before_position)
		WHERE ledger_events.account = mark.account
			AND ledger_events.position >= mark.from_position AND ledger_events.position < mark.before_position
			AND NOT ledger_events.forgotten
		RETURNING ledger_events.position
	)
	INSERT INTO ledger_forgotten_untold (position) SELECT position FROM forgotten ON CONFLICT DO NOTHING
`

func saveForgotten(ctx context.Context, tx cppg.Querier, marks inmemory_ledger_storage.Marks, head int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM ledger_forgotten WHERE before_position <= $1`, head); err != nil {
		return fmt.Errorf("failed to delete forgotten scopes: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM ledger_forgotten_accounts WHERE before_position <= $1`, head); err != nil {
		return fmt.Errorf("failed to delete forgotten accounts: %w", err)
	}

	var scopes, accounts spans
	for _, caller := range slices.SortedFunc(maps.Keys(marks.Forgotten), compareCallers) {
		if caller.Account != "" {
			accounts.add(caller.Account, marks.Forgotten[caller])
			continue
		}
		scopes.add(caller.Scope, marks.Forgotten[caller])
	}

	var written int64
	if len(scopes.callers) > 0 {
		marked, err := tx.ExecContext(ctx, `
			INSERT INTO ledger_forgotten (scope, from_position, before_position)
			SELECT * FROM unnest($1::text[], $2::bigint[], $3::bigint[])
			ON CONFLICT (scope) DO UPDATE
			SET from_position = EXCLUDED.from_position, before_position = EXCLUDED.before_position
			WHERE ledger_forgotten.before_position < EXCLUDED.before_position
		`, scopes.args()...)
		if err != nil {
			return fmt.Errorf("failed to write forgotten scopes: %w", err)
		}
		rows, err := marked.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to count the forgotten scopes written: %w", err)
		}
		written += rows
		if _, err := tx.ExecContext(ctx, forgetScopesEvents, append(scopes.args(), head)...); err != nil {
			return fmt.Errorf("failed to forget the events of forgotten scopes: %w", err)
		}
	}

	if len(accounts.callers) > 0 {
		marked, err := tx.ExecContext(ctx, `
			INSERT INTO ledger_forgotten_accounts (account, from_position, before_position)
			SELECT * FROM unnest($1::uuid[], $2::bigint[], $3::bigint[])
			ON CONFLICT (account) DO UPDATE
			SET from_position = EXCLUDED.from_position, before_position = EXCLUDED.before_position
			WHERE ledger_forgotten_accounts.before_position < EXCLUDED.before_position
		`, accounts.args()...)
		if err != nil {
			return fmt.Errorf("failed to write forgotten accounts: %w", err)
		}
		rows, err := marked.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to count the forgotten accounts written: %w", err)
		}
		written += rows
		if _, err := tx.ExecContext(ctx, forgetAccountsEvents, accounts.args()...); err != nil {
			return fmt.Errorf("failed to forget the events of forgotten accounts: %w", err)
		}
	}

	if written == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ledger_forgetting (forgetting) VALUES (1)
		ON CONFLICT (singleton) DO UPDATE SET forgetting = ledger_forgetting.forgetting + 1
	`); err != nil {
		return fmt.Errorf("failed to count a revert that forgot more: %w", err)
	}
	return nil
}

type spans struct {
	callers        []string
	froms, befores []int64
}

func (s *spans) add(caller string, read ledger.Span) {
	s.callers = append(s.callers, caller)
	s.froms = append(s.froms, int64(read.From))       //nolint:gosec // a position fits a bigint.
	s.befores = append(s.befores, int64(read.Before)) //nolint:gosec // a position fits a bigint.
}

func (s spans) args() []any {
	return []any{pq.Array(s.callers), pq.Array(s.froms), pq.Array(s.befores)}
}

func compareCallers(a, b ledger.Caller) int {
	return cmp.Or(cmp.Compare(a.Scope, b.Scope), cmp.Compare(a.Account, b.Account))
}

func jsonOrNull(payload []byte) any {
	if payload == nil {
		return nil
	}
	return string(payload)
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
