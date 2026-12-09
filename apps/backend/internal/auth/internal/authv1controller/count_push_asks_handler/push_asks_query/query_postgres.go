package push_asks_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	authv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/auth/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var (
	ErrUnknownStep   = errors.New("a push ask step this build does not know")
	ErrUnknownDevice = errors.New("a device this build does not know")
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

// An anonymized step names nobody, so it counts as an account of its own.
const counts = `
	SELECT step::text AS step_name, device::text AS device_name, reask, count(DISTINCT coalesce(account_id, id))
	FROM push_asks
	WHERE ($1::timestamptz IS NULL OR taken_at >= $1)
		AND ($2::timestamptz IS NULL OR taken_at < $2)
	GROUP BY step, device, reask
	ORDER BY reask, step, device
`

var steps = map[string]authv1.PushAskStep{
	"shown":   authv1.PushAskStep_PUSH_ASK_STEP_SHOWN,
	"yes":     authv1.PushAskStep_PUSH_ASK_STEP_YES,
	"no":      authv1.PushAskStep_PUSH_ASK_STEP_NO,
	"granted": authv1.PushAskStep_PUSH_ASK_STEP_GRANTED,
	"denied":  authv1.PushAskStep_PUSH_ASK_STEP_DENIED,
}

var devices = map[string]authv1.Device{
	"android": authv1.Device_DEVICE_ANDROID,
	"iphone":  authv1.Device_DEVICE_IPHONE,
	"desktop": authv1.Device_DEVICE_DESKTOP,
	"other":   authv1.Device_DEVICE_OTHER,
}

// A zero since or until is no bound.
func (q *PostgresQuery) Counts(ctx context.Context, since, until time.Time) (*authv1.CountPushAsksResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, counts, bound(since), bound(until))
	if err != nil {
		return nil, fmt.Errorf("failed to count the push asks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	counted := &authv1.CountPushAsksResponse{}
	for rows.Next() {
		var (
			step     string
			device   string
			reask    bool
			accounts uint32
		)
		if err := rows.Scan(&step, &device, &reask, &accounts); err != nil {
			return nil, fmt.Errorf("failed to read a count of push asks: %w", err)
		}
		knownStep, ok := steps[step]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownStep, step)
		}
		knownDevice, ok := devices[device]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownDevice, device)
		}
		counted.Counts = append(counted.Counts, &authv1.PushAskCount{
			Step: knownStep, Device: knownDevice, Accounts: accounts, Reask: reask,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the counts of push asks: %w", err)
	}
	return counted, nil
}

func bound(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at.UTC(), Valid: !at.IsZero()}
}
