package postgres_rules_store

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"

	lobbiesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/lobbies/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/rules"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// The one document of the rules table, which migration 20261213200000_lobbies seeds.
type Store struct {
	db cppg.Conn
}

func (s *Store) Rules(ctx context.Context) (lobby.Rules, error) {
	var kept []byte
	if err := s.db.On(ctx).QueryRowContext(ctx, `SELECT rules FROM rules`).Scan(&kept); err != nil {
		return lobby.Rules{}, fmt.Errorf("failed to read the lobbies' rules: %w", err)
	}
	var message lobbiesv1.Rules
	if err := protojson.Unmarshal(kept, &message); err != nil {
		return lobby.Rules{}, fmt.Errorf("the lobbies' rules kept are no lobbies.v1.Rules: %w", err)
	}
	return rules.RulesOf(&message) //nolint:wrapcheck // it names every number that cannot play.
}

func (s *Store) Save(ctx context.Context, kept lobby.Rules) error {
	document, err := protojson.Marshal(rules.Snapshot(kept))
	if err != nil {
		return fmt.Errorf("failed to write the lobbies' rules: %w", err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO rules (rules) VALUES ($1) ON CONFLICT (singleton) DO UPDATE SET rules = EXCLUDED.rules
	`, string(document)); err != nil {
		return fmt.Errorf("failed to keep the lobbies' rules: %w", err)
	}
	return nil
}
