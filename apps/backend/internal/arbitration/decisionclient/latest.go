package decisionclient

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"connectrpc.com/connect"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type Client interface {
	LatestDecisions(context.Context, *connect.Request[v1.LatestDecisionsRequest]) (*connect.Response[v1.LatestDecisionsResponse], error)
}

type Batch struct {
	IDs       []byte
	Filled    uint64
	Unmatched uint64
}

func Latest(ctx context.Context, client Client, task string, rows *sql.Rows) (Batch, error) {
	defer func() { _ = rows.Close() }()
	var subjects []string
	for rows.Next() {
		var subject string
		if err := rows.Scan(&subject); err != nil {
			return Batch{}, fmt.Errorf("read subject: %w", err)
		}
		subjects = append(subjects, subject)
	}
	if err := rows.Err(); err != nil {
		return Batch{}, fmt.Errorf("read subjects: %w", err)
	}
	ids := map[string]string{}
	for page := range slices.Chunk(subjects, 500) {
		res, err := client.LatestDecisions(ctx, connect.NewRequest(&v1.LatestDecisionsRequest{TaskName: task, Subjects: page}))
		if err != nil {
			return Batch{}, fmt.Errorf("read decision ids: %w", err)
		}
		for _, subject := range page {
			if id := res.Msg.GetDecisionIds()[subject]; id != "" {
				ids[subject] = id
			}
		}
	}
	data, err := json.Marshal(ids)
	if err != nil {
		return Batch{}, fmt.Errorf("encode ids: %w", err)
	}
	return Batch{IDs: data, Filled: uint64(len(ids)), Unmatched: uint64(len(subjects)) - uint64(len(ids))}, nil
}
