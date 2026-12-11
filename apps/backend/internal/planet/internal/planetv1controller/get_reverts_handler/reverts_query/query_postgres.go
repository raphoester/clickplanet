package reverts_query

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/reverts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// The newest only: a page shows a player's last reverts, and a revert of the same player gives back nothing more.
const shown = 20

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Reverts(ctx context.Context, caller ledger.Caller) (*planetv1.GetRevertsResponse, error) {
	kind, key := "scope", caller.Scope
	if caller.Account != "" {
		kind, key = "account", caller.Account
	}
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT id, dry_run, state::text, asked_at, changed_at, operator_id, client, touched, held, restored, shields
		FROM reverts WHERE kind = $1::caller_kind AND caller = $2 ORDER BY asked_at DESC, id DESC LIMIT $3
	`, kind, key, shown)
	if err != nil {
		return nil, fmt.Errorf("failed to read the reverts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	answer := &planetv1.GetRevertsResponse{}
	for rows.Next() {
		var (
			id                               uuid.UUID
			operator                         uuid.NullUUID
			state, client                    string
			asked, changed                   time.Time
			dryRun                           bool
			touched, held, restored, shields int64
		)
		if err := rows.Scan(&id, &dryRun, &state, &asked, &changed, &operator, &client,
			&touched, &held, &restored, &shields); err != nil {
			return nil, fmt.Errorf("failed to read a revert: %w", err)
		}
		kept, err := stateOf(reverts.State(state))
		if err != nil {
			return nil, err
		}
		answer.Reverts = append(answer.Reverts, &planetv1.Revert{
			RevertId: id.String(), Scope: caller.Scope, AccountId: caller.Account, DryRun: dryRun, State: kept,
			AskedAt: timestamppb.New(asked), ChangedAt: timestamppb.New(changed),
			OperatorAccountId: operatorOf(operator), Client: client,
			Touched:  uint32(touched),  //nolint:gosec // a tile count, bounded by the map.
			Held:     uint32(held),     //nolint:gosec // a tile count, bounded by the map.
			Restored: uint32(restored), //nolint:gosec // a tile count, bounded by the map.
			Shields:  uint32(shields),  //nolint:gosec // a shield count, bounded by the map.
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the reverts: %w", err)
	}

	return answer, nil
}

func stateOf(state reverts.State) (planetv1.RevertState, error) {
	switch state {
	case reverts.Waiting:
		return planetv1.RevertState_REVERT_STATE_WAITING, nil
	case reverts.Running:
		return planetv1.RevertState_REVERT_STATE_RUNNING, nil
	case reverts.Done:
		return planetv1.RevertState_REVERT_STATE_DONE, nil
	case reverts.Failed:
		return planetv1.RevertState_REVERT_STATE_FAILED, nil
	case reverts.Stopped:
		return planetv1.RevertState_REVERT_STATE_STOPPED, nil
	}
	return planetv1.RevertState_REVERT_STATE_UNSPECIFIED, fmt.Errorf("a revert is %q, which is no state", state)
}

func operatorOf(operator uuid.NullUUID) string {
	if !operator.Valid {
		return ""
	}
	return operator.UUID.String()
}
