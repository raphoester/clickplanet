package backfill_decision_ids_handler

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/decisionclient"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

type BackfillHandler struct {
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
		result, err := h.DB.On(ctx).ExecContext(ctx, `
            UPDATE judgements t SET decision_id = d.value
            FROM jsonb_each_text($1::jsonb) d
            WHERE t.report_id = d.key::uuid AND t.decision_id = ''
        `, string(batch.IDs))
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
