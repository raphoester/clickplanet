// Package mailings_query reads the marketing mails kept, the newest first, as the operator's list shows them, with
// what the shop counts of the visits their links started.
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
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/mailings"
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

// Counted is what the shop counts of one source: the Stripe pages opened, and the ones paid.
type Counted struct {
	Opened uint32
	Paid   uint32
}

// Funnel is the shop's count per source (rpc_shop_funnel): a source it answers nothing for counted none.
type Funnel interface {
	Funnel(ctx context.Context, sources []string) (map[string]Counted, error)
}

func NewPostgresQuery(db cppg.Conn, funnel Funnel) PostgresQuery {
	return PostgresQuery{db: db, funnel: funnel}
}

type PostgresQuery struct {
	db     cppg.Conn
	funnel Funnel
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
	if err := q.count(ctx, answer.Mailings); err != nil {
		return nil, err
	}
	return answer, nil
}

// count asks the shop, once for every mail read, the pages opened in the visits each mail's links started and the
// ones paid: sent → clicked → page opened → paid.
func (q PostgresQuery) count(ctx context.Context, listed []*promov1.Mailing) error {
	if len(listed) == 0 {
		return nil
	}
	sources := make([]string, 0, len(listed))
	for _, mailing := range listed {
		id, err := mailings.MailIDOf(mailing.GetId())
		if err != nil {
			return fmt.Errorf("a mail kept: %w", err)
		}
		sources = append(sources, id.Source())
	}
	counted, err := q.funnel.Funnel(ctx, sources)
	if err != nil {
		return fmt.Errorf("failed to ask the shop what the mails' visits paid: %w", err)
	}
	for i, mailing := range listed {
		mailing.CheckoutsOpened, mailing.Paid = counted[sources[i]].Opened, counted[sources[i]].Paid
	}
	return nil
}
