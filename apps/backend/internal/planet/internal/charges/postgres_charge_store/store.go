package postgres_charge_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/charges"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

const chargeLock = 0x63686172

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

var _ charges.Store = (*Store)(nil)

func (s *Store) Change(
	ctx context.Context,
	holder charges.Holder,
	change func(charges.Held) (charges.Held, error),
) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, chargeLock, string(holder)); err != nil {
			return fmt.Errorf("failed to lock the charges: %w", err)
		}

		before, err := heldBy(ctx, tx, holder)
		if err != nil {
			return err
		}

		after, err := change(before)
		if err != nil {
			return err
		}

		if after != before {
			if err := keep(ctx, tx, holder, after); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) Held(ctx context.Context, holder charges.Holder) (charges.Held, error) {
	return heldBy(ctx, s.db.On(ctx), holder)
}

func keep(ctx context.Context, tx cppg.Querier, holder charges.Holder, held charges.Held) error {
	if held.Empty() {
		if _, err := tx.ExecContext(ctx, `DELETE FROM charges WHERE account = $1`, string(holder)); err != nil {
			return fmt.Errorf("failed to delete a spent hand: %w", err)
		}
		return nil
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO charges (account, refills, bombs, enclosures, spread_clicks, shields, viruses, mines, rallies, traps,
			shield_storage_level, spread_storage_level, enclose_storage_level, refill_storage_level,
			virus_storage_level, trap_storage_level, bomb_storage_level, mine_storage_level, rally_storage_level)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		ON CONFLICT (account) DO UPDATE SET
			refills = EXCLUDED.refills,
			bombs = EXCLUDED.bombs,
			enclosures = EXCLUDED.enclosures,
			spread_clicks = EXCLUDED.spread_clicks,
			shields = EXCLUDED.shields,
			viruses = EXCLUDED.viruses,
			mines = EXCLUDED.mines,
			rallies = EXCLUDED.rallies,
			traps = EXCLUDED.traps,
			shield_storage_level = EXCLUDED.shield_storage_level,
			spread_storage_level = EXCLUDED.spread_storage_level,
			enclose_storage_level = EXCLUDED.enclose_storage_level,
			refill_storage_level = EXCLUDED.refill_storage_level,
			virus_storage_level = EXCLUDED.virus_storage_level,
			trap_storage_level = EXCLUDED.trap_storage_level,
			bomb_storage_level = EXCLUDED.bomb_storage_level,
			mine_storage_level = EXCLUDED.mine_storage_level,
			rally_storage_level = EXCLUDED.rally_storage_level
	`, string(holder), held.Refills, held.Bombs, held.Enclosures, held.SpreadClicks, held.Shields, held.Viruses,
		held.Mines, held.Rallies, held.Traps, held.ShieldStorageLevel, held.SpreadStorageLevel,
		held.EncloseStorageLevel, held.RefillStorageLevel, held.VirusStorageLevel, held.TrapStorageLevel,
		held.BombStorageLevel, held.MineStorageLevel, held.RallyStorageLevel); err != nil {
		return fmt.Errorf("failed to write the hand: %w", err)
	}
	return nil
}

func heldBy(ctx context.Context, db cppg.Querier, holder charges.Holder) (charges.Held, error) {
	var held charges.Held
	err := db.QueryRowContext(ctx,
		`SELECT refills, bombs, enclosures, spread_clicks, shields, viruses, mines, rallies, traps,
			shield_storage_level, spread_storage_level, enclose_storage_level, refill_storage_level,
			virus_storage_level, trap_storage_level, bomb_storage_level, mine_storage_level, rally_storage_level
		FROM charges WHERE account = $1`,
		string(holder)).
		Scan(&held.Refills, &held.Bombs, &held.Enclosures, &held.SpreadClicks, &held.Shields, &held.Viruses, &held.Mines,
			&held.Rallies, &held.Traps, &held.ShieldStorageLevel, &held.SpreadStorageLevel,
			&held.EncloseStorageLevel, &held.RefillStorageLevel, &held.VirusStorageLevel, &held.TrapStorageLevel,
			&held.BombStorageLevel, &held.MineStorageLevel, &held.RallyStorageLevel)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return charges.Held{}, nil
	case err != nil:
		return charges.Held{}, fmt.Errorf("failed to read the hand: %w", err)
	}

	return held, nil
}
