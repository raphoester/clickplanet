package push_sends_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	alertsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/alerts/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrUnknownDevice = errors.New("a device this build does not know")

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

const counts = `
	SELECT device::text AS device_name, count(*), count(opened_at)
	FROM push_sends
	WHERE ($1::timestamptz IS NULL OR sent_at >= $1)
		AND ($2::timestamptz IS NULL OR sent_at < $2)
	GROUP BY device
	ORDER BY device
`

var devices = map[string]alertsv1.PushDevice{
	"android": alertsv1.PushDevice_PUSH_DEVICE_ANDROID,
	"iphone":  alertsv1.PushDevice_PUSH_DEVICE_IPHONE,
	"desktop": alertsv1.PushDevice_PUSH_DEVICE_DESKTOP,
	"other":   alertsv1.PushDevice_PUSH_DEVICE_OTHER,
}

// A zero since or until is no bound.
func (q *PostgresQuery) Counts(ctx context.Context, since, until time.Time) (*alertsv1.CountPushSendsResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, counts, bound(since), bound(until))
	if err != nil {
		return nil, fmt.Errorf("failed to count the push sends: %w", err)
	}
	defer func() { _ = rows.Close() }()

	counted := &alertsv1.CountPushSendsResponse{}
	for rows.Next() {
		var (
			device       string
			sent, opened uint32
		)
		if err := rows.Scan(&device, &sent, &opened); err != nil {
			return nil, fmt.Errorf("failed to read a count of push sends: %w", err)
		}
		known, ok := devices[device]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownDevice, device)
		}
		counted.Counts = append(counted.Counts, &alertsv1.PushSendCount{Device: known, Sent: sent, Opened: opened})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the counts of push sends: %w", err)
	}
	return counted, nil
}

func bound(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at.UTC(), Valid: !at.IsZero()}
}
