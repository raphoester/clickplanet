package bans_query

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	antibotv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/antibot/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/antibot/internal/bans"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Bans(ctx context.Context, caller bans.Caller) ([]*antibotv1.BanEntry, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT caller::text, key, at, change::text, offence, until, cause, imported FROM ban_history
		WHERE (caller = 'scope' AND key = $1) OR (caller = 'account' AND key = $2)
		ORDER BY at DESC, id DESC`, caller.Scope, caller.Account)
	if err != nil {
		return nil, fmt.Errorf("failed to read the ban history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	entries := []*antibotv1.BanEntry{}
	for rows.Next() {
		var (
			kind, key, change string
			at, until         time.Time
			offence           uint32
			cause             []byte
			entry             = &antibotv1.BanEntry{Cause: &antibotv1.BanCause{}}
		)
		if err := rows.Scan(&kind, &key, &at, &change, &offence, &until, &cause, &entry.Imported); err != nil {
			return nil, fmt.Errorf("failed to read a ban of the history: %w", err)
		}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(cause, entry.Cause); err != nil {
			return nil, fmt.Errorf("failed to decode a ban's cause: %w", err)
		}
		entry.At, entry.Until, entry.Offence = timestamppb.New(at), timestamppb.New(until), offence
		entry.Change = antibotv1.BanChange_BAN_CHANGE_GIVEN
		if change == "lifted" {
			entry.Change = antibotv1.BanChange_BAN_CHANGE_LIFTED
		}
		entry.Caller = &antibotv1.BanEntry_Scope{Scope: key}
		if kind == "account" {
			entry.Caller = &antibotv1.BanEntry_AccountId{AccountId: key}
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the ban history: %w", err)
	}
	return entries, nil
}
