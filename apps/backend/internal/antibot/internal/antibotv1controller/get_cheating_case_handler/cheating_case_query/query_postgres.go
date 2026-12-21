package cheating_case_query

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/cheating_cases"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrNoCase = errors.New("no case is frozen for this report")

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) CheatingCase(ctx context.Context, report cheating_cases.ReportID) (*antibotv1.GetCheatingCaseResponse, error) {
	var (
		answer                          = &antibotv1.GetCheatingCaseResponse{ReportId: report.String()}
		reporter                        uuid.NullUUID
		reportedAt, frozenAt, since, to time.Time
		capture                         string
	)
	err := q.db.On(ctx).QueryRowContext(ctx, `
		SELECT reporter, text, reported_at, frozen_at, capture::text, since, until,decision_id,suggestion,why FROM cheating_cases WHERE report_id = $1`,
		uuid.UUID(report)).Scan(&reporter, &answer.Text, &reportedAt, &frozenAt, &capture, &since, &to, &answer.DecisionId, &answer.Suggestion, &answer.Why)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("%w: %s", ErrNoCase, report)
	case err != nil:
		return nil, fmt.Errorf("failed to read the case: %w", err)
	}
	if reporter.Valid {
		answer.ReporterAccountId = reporter.UUID.String()
	}
	answer.ReportedAt, answer.FrozenAt = timestamppb.New(reportedAt), timestamppb.New(frozenAt)
	answer.Since, answer.Until = timestamppb.New(since), timestamppb.New(to)
	answer.Backfilled = cheating_cases.Capture(capture) == cheating_cases.Backfill

	rings, err := q.accounts(ctx, report, answer)
	if err != nil {
		return nil, err
	}
	for i := range rings {
		for j := i + 1; j < len(rings); j++ {
			answer.Pairs = append(answer.Pairs, pairOf(rings[i], rings[j], to.Sub(since)))
		}
	}
	return answer, nil
}

func (q *PostgresQuery) accounts(
	ctx context.Context, report cheating_cases.ReportID, answer *antibotv1.GetCheatingCaseResponse,
) ([]ring, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx,
		`SELECT label, account, reported, made_at, takes FROM cheating_case_accounts WHERE report_id = $1`, uuid.UUID(report))
	if err != nil {
		return nil, fmt.Errorf("failed to read the case's accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var rings []ring
	for rows.Next() {
		var (
			account = &antibotv1.CaseAccount{}
			id      uuid.NullUUID
			madeAt  sql.NullTime
			encoded []byte
		)
		if err := rows.Scan(&account.Label, &id, &account.Reported, &madeAt, &encoded); err != nil {
			return nil, fmt.Errorf("failed to read an account of the case: %w", err)
		}
		if id.Valid {
			account.AccountId = id.UUID.String()
		}
		if madeAt.Valid {
			account.MadeAt = timestamppb.New(madeAt.Time)
		}
		takes, err := cheating_cases.DecodedTakes(encoded)
		if err != nil {
			return nil, fmt.Errorf("the account %s of the case: %w", account.Label, err)
		}
		taken := ringOf(account.Label, takes)
		taken.summary(account)
		answer.Accounts = append(answer.Accounts, account)
		rings = append(rings, taken)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the case's accounts: %w", err)
	}

	slices.SortFunc(answer.Accounts, func(a, b *antibotv1.CaseAccount) int {
		return cmp.Compare(cheating_cases.LabelRank(a.GetLabel()), cheating_cases.LabelRank(b.GetLabel()))
	})
	slices.SortFunc(rings, func(a, b ring) int {
		return cmp.Compare(cheating_cases.LabelRank(a.label), cheating_cases.LabelRank(b.label))
	})
	return rings, nil
}
