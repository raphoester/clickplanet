package backfill_decision_ids_handler

import (
	"context"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/decisionclient"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type BackfillHandler struct {
	Support interface {
		LinkReportDecisions(context.Context, *connect.Request[supportv1.LinkReportDecisionsRequest]) (*connect.Response[supportv1.LinkReportDecisionsResponse], error)
	}
	DB     cppg.Conn
	Client decisionclient.Client
}

func (h BackfillHandler) BackfillChatDecisionIds( //nolint:revive // Connect fixes the method name.
	ctx context.Context, req *connect.Request[v1.BackfillChatDecisionIdsRequest],
) (*connect.Response[v1.BackfillChatDecisionIdsResponse], error) {
	rows, err := h.DB.On(ctx).QueryContext(ctx, "SELECT report_id FROM judgements WHERE decision_id=''")
	if err != nil {
		return nil, fmt.Errorf("read unlinked subjects: %w", err)
	}
	batch, err := decisionclient.Latest(ctx, h.Client, judgements.Task, rows)
	if err != nil {
		return nil, fmt.Errorf("match decisions: %w", err)
	}
	if !req.Msg.GetDryRun() {
		if err := h.linkReports(ctx, string(batch.IDs)); err != nil {
			return nil, err
		}
		result, err := h.DB.On(ctx).ExecContext(ctx, `
			WITH links AS (
				SELECT j.report_id, j.xmin AS writer, j.judged_at, j.reason, d.value AS decision_id
				FROM judgements j JOIN jsonb_each_text($1::jsonb) d ON j.report_id = d.key::uuid
				WHERE j.decision_id = '' FOR UPDATE OF j
			), actions AS (
				UPDATE moderation m SET decision_id = l.decision_id FROM links l
				WHERE m.xmin = l.writer AND NOT m.reversed AND m.decision_id = '' AND m.client = $2 AND m.operator_id IS NULL
					AND m.acted_at >= l.judged_at AND starts_with(l.reason, m.reason || '; ')
					AND NOT EXISTS (SELECT 1 FROM judgements j WHERE j.xmin = l.writer AND j.report_id <> l.report_id)
				RETURNING m.message_id, m.acted_at, m.account_id, m.mute_kind, m.decision_id, l.writer
			), linked_removals AS (
				UPDATE removals r SET decision_id = a.decision_id FROM actions a
				WHERE r.xmin = a.writer AND r.message_id = a.message_id AND r.removed_at = a.acted_at AND r.decision_id = ''
			)
			UPDATE judgements j SET decision_id = l.decision_id, mute_id = COALESCE(j.mute_id, (
				SELECT m.id FROM actions a JOIN mutes m ON m.xmin = a.writer AND m.account_id = a.account_id
					AND m.kind = a.mute_kind AND m.muted_at = a.acted_at WHERE a.decision_id = l.decision_id
			)) FROM links l WHERE j.report_id = l.report_id
		`, string(batch.IDs), judgements.Client)
		if err != nil {
			return nil, fmt.Errorf("link decisions: %w", err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return nil, fmt.Errorf("count decisions: %w", err)
		}
		batch.Filled = uint64(max(0, count))
	}
	return connect.NewResponse(&v1.BackfillChatDecisionIdsResponse{Filled: batch.Filled, Unmatched: batch.Unmatched}), nil
}

func (h BackfillHandler) linkReports(ctx context.Context, ids string) error {
	rows, err := h.DB.On(ctx).QueryContext(ctx, `
		SELECT j.report_id, d.value, j.verdict, j.reason
		FROM judgements j JOIN jsonb_each_text($1::jsonb) d ON j.report_id = d.key::uuid
		WHERE j.decision_id = '' AND j.verdict IN ('acted', 'dismissed')
		`, ids)
	if err != nil {
		return fmt.Errorf("read closed reports: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var links []*supportv1.InternalDecideReportRequest
	for rows.Next() {
		var verdict, reason string
		link := &supportv1.InternalDecideReportRequest{}
		if err := rows.Scan(&link.ReportId, &link.DecisionId, &verdict, &reason); err != nil {
			return fmt.Errorf("read closed report: %w", err)
		}
		link.Comment = judgements.Client + ": " + reason
		switch verdict {
		case judgements.Acted.String():
			link.Outcome = supportv1.ReportOutcome_REPORT_OUTCOME_ACTED
		case judgements.Dismissed.String():
			link.Outcome = supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read closed reports: %w", err)
	}
	for page := range slices.Chunk(links, 500) {
		if _, err := h.Support.LinkReportDecisions(ctx, connect.NewRequest(&supportv1.LinkReportDecisionsRequest{Decisions: page})); err != nil {
			return fmt.Errorf("link closed reports: %w", err)
		}
	}
	return nil
}
