package postgres_judgement_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/moderation"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

func (s *Store) MuteTarget(ctx context.Context, id mutes.MuteID) (messages.AccountID, mutes.Kind, error) {
	var account uuid.UUID
	var kind string
	err := s.db.On(ctx).QueryRowContext(ctx, "SELECT account_id,kind FROM mutes WHERE id=$1 FOR UPDATE", uuid.UUID(id)).Scan(&account, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return messages.NoAccount, 0, mutes.ErrNotMuted
	}
	if err != nil {
		return messages.NoAccount, 0, fmt.Errorf("read mute: %w", err)
	}
	for _, k := range []mutes.Kind{mutes.Chat, mutes.Gifs} {
		if k.String() == kind {
			return messages.AccountID(account), k, nil
		}
	}
	return messages.NoAccount, 0, fmt.Errorf("mute kind %q: %w", kind, judgements.ErrInvalidReport)
}

func (s *Store) Account(ctx context.Context, id moderation.DecisionID) (messages.AccountID, error) {
	var account uuid.UUID
	err := s.db.On(ctx).QueryRowContext(ctx, `
 SELECT account_id FROM moderation WHERE decision_id=$1 AND account_id IS NOT NULL LIMIT 1
 `, string(id)).Scan(&account)
	if errors.Is(err, sql.ErrNoRows) {
		return messages.NoAccount, nil
	}
	if err != nil {
		return messages.NoAccount, fmt.Errorf("read account: %w", err)
	}
	return messages.AccountID(account), nil
}

func (s *Store) CorrectSteps(ctx context.Context, steps map[moderation.DecisionID]int) error {
	for id, step := range steps {
		if _, err := s.db.On(ctx).ExecContext(ctx, "UPDATE moderation SET corrected_step = $2 WHERE decision_id = $1", string(id), step); err != nil {
			return fmt.Errorf("correct offence: %w", err)
		}
	}
	return nil
}

func (s *Store) Restore(ctx context.Context, report judgements.ReportID, id moderation.DecisionID) error {
	tx := s.db.On(ctx)
	if _, err := tx.ExecContext(ctx, "UPDATE judgements SET reversed=true WHERE report_id=$1 AND decision_id=$2", uuid.UUID(report), string(id)); err != nil {
		return fmt.Errorf("record reversal: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE moderation SET reversed=true WHERE decision_id=$1", string(id)); err != nil {
		return fmt.Errorf("remove offence: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM removals WHERE decision_id=$1", string(id)); err != nil {
		return fmt.Errorf("restore messages: %w", err)
	}
	return nil
}
