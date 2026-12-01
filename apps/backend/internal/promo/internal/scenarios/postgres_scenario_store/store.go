package postgres_scenario_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	promov1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/promo/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/scenarios/scenariomessage"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

// Each scenario is promo.v1.Scenario as protojson: the operator's read is the document as kept.
type Store struct {
	db cppg.Conn
}

var _ scenarios.Store = (*Store)(nil)

func (s *Store) All(ctx context.Context) ([]scenarios.Scenario, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `SELECT document FROM scenarios ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var all []scenarios.Scenario
	for rows.Next() {
		var document []byte
		if err := rows.Scan(&document); err != nil {
			return nil, fmt.Errorf("failed to read a scenario: %w", err)
		}
		scenario, err := restored(document)
		if err != nil {
			return nil, err
		}
		all = append(all, scenario)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the scenarios: %w", err)
	}
	return all, nil
}

func (s *Store) Scenario(ctx context.Context, name scenarios.Name) (scenarios.Scenario, error) {
	var document []byte
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT document FROM scenarios WHERE name = $1`, string(name)).
		Scan(&document)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return scenarios.Scenario{}, fmt.Errorf("%w: %q", scenarios.ErrUnknownScenario, name)
	case err != nil:
		return scenarios.Scenario{}, fmt.Errorf("failed to read the scenario %q: %w", name, err)
	}
	return restored(document)
}

func (s *Store) Save(ctx context.Context, scenario scenarios.Scenario, at time.Time) error {
	document, err := protojson.Marshal(scenariomessage.Encode(scenario.TakeSnapshot()))
	if err != nil {
		return fmt.Errorf("failed to write the scenario %q: %w", scenario.Name(), err)
	}
	if _, err := s.db.On(ctx).ExecContext(ctx, `
		INSERT INTO scenarios (name, document, saved_at) VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE SET document = EXCLUDED.document, saved_at = EXCLUDED.saved_at
	`, string(scenario.Name()), document, at.UTC()); err != nil {
		return fmt.Errorf("failed to save the scenario %q: %w", scenario.Name(), err)
	}
	return nil
}

// A document the rules no longer take refuses the read: a rollback past a rule, or a hand's edit.
func restored(document []byte) (scenarios.Scenario, error) {
	message := &promov1.Scenario{}
	if err := protojson.Unmarshal(document, message); err != nil {
		return scenarios.Scenario{}, fmt.Errorf("a scenario kept is no promo.v1.Scenario: %w", err)
	}
	scenario, err := scenariomessage.Decode(message).Restore()
	if err != nil {
		return scenarios.Scenario{}, fmt.Errorf("the scenario %q kept: %w", message.GetName(), err)
	}
	return scenario, nil
}
