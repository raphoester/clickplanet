// Package mailings_query reads the marketing mails kept, the newest first, as the operator's list shows them.
package mailings_query

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

// The most a read answers.
const Limit = 500

var (
	ErrUnknownVersion = errors.New("a mail kept is in a version this build does not know")
	ErrUnknownOutcome = errors.New("a mail kept has an outcome this build does not know")
)

// The kinds the mailings keep, as the wire names them: promo's own copy of the scenarios' four versions.
var versions = map[string]promov1.MailVersionKind{
	"one":         promov1.MailVersionKind_MAIL_VERSION_KIND_ONE,
	"several":     promov1.MailVersionKind_MAIL_VERSION_KIND_SEVERAL,
	"saleOne":     promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_ONE,
	"saleSeveral": promov1.MailVersionKind_MAIL_VERSION_KIND_SALE_SEVERAL,
}

var outcomes = map[string]promov1.MailOutcome{
	"kept":    promov1.MailOutcome_MAIL_OUTCOME_KEPT,
	"sent":    promov1.MailOutcome_MAIL_OUTCOME_SENT,
	"failed":  promov1.MailOutcome_MAIL_OUTCOME_FAILED,
	"bounced": promov1.MailOutcome_MAIL_OUTCOME_BOUNCED,
}

func NewPostgresQuery(db cppg.Conn) PostgresQuery {
	return PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q PostgresQuery) Mailings(ctx context.Context, since time.Time) (*promov1.ListMailingsResponse, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT mail_id::text, account_id::text, scenario, step + 1, version, language, items, kept_at, outcome, clicked_at
		FROM mailings WHERE kept_at >= $1
		ORDER BY kept_at DESC, mail_id
		LIMIT $2
	`, since.UTC(), Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read the mails kept: %w", err)
	}
	defer func() { _ = rows.Close() }()
	answer := &promov1.ListMailingsResponse{}
	for rows.Next() {
		var (
			mailing          promov1.Mailing
			version, outcome string
			items            []byte
			keptAt           time.Time
			clickedAt        sql.NullTime
		)
		if err := rows.Scan(&mailing.Id, &mailing.AccountId, &mailing.Scenario, &mailing.Step, &version,
			&mailing.Language, &items, &keptAt, &outcome, &clickedAt); err != nil {
			return nil, fmt.Errorf("failed to read a mail kept: %w", err)
		}
		var ok bool
		if mailing.Version, ok = versions[version]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownVersion, version)
		}
		if mailing.Outcome, ok = outcomes[outcome]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownOutcome, outcome)
		}
		if err := json.Unmarshal(items, &mailing.Items); err != nil {
			return nil, fmt.Errorf("failed to read what a mail was about: %w", err)
		}
		mailing.KeptAt = timestamppb.New(keptAt)
		if clickedAt.Valid {
			mailing.ClickedAt = timestamppb.New(clickedAt.Time)
		}
		answer.Mailings = append(answer.Mailings, &mailing)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the mails kept: %w", err)
	}
	return answer, nil
}
