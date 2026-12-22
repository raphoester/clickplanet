package postgres_stats_store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/stats"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

func New(db cppg.Conn) *Store {
	return &Store{db: db}
}

type Store struct {
	db cppg.Conn
}

const statsColumns = `account_id, tiles_taken, streak_current, streak_best, streak_last_day, messages_sent,
	bombs_dropped, tiles_fortified, bonuses_claimed, right_answers, missions_done, counted_takes_below, counted_bombs_below,
	counted_fortifies_below, counted_messages_until, counted_bonuses_until, counted_answers_until, counted_takes_below_index,
	days_played, missions_by_kind, forgiven_days, fish_fried, freezes_held, frozen_days, freeze_grants,
	streak_lost_on, streak_lost_last_day, streak_lost_days, void_strikes`

func (s *Store) Stats(ctx context.Context, account accounts.AccountID) (stats.Stats, error) {
	return statsOf(s.db.On(ctx).QueryRowContext(ctx, `SELECT `+statsColumns+` FROM stats WHERE account_id = $1`, uuid.UUID(account)))
}

const statsLock = 0x706c6179

func (s *Store) Record(ctx context.Context, account accounts.AccountID, change func(stats.Stats) stats.Stats) error {
	return s.record(ctx, account, func(_ context.Context, current stats.Stats) (stats.Stats, bool, error) {
		return change(current), true, nil
	})
}

// A paid decision may commit without writing stats, even for an account with no row.
func (s *Store) record(ctx context.Context, account accounts.AccountID, change func(context.Context, stats.Stats) (stats.Stats, bool, error)) error {
	return s.db.InTx(ctx, func(ctx context.Context) error {
		tx := s.db.On(ctx)
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, statsLock, account.String()); err != nil {
			return fmt.Errorf("failed to lock the account's stats: %w", err)
		}

		current, err := statsOf(tx.QueryRowContext(ctx, `SELECT `+statsColumns+` FROM stats WHERE account_id = $1`, uuid.UUID(account)))
		if errors.Is(err, stats.ErrNoStats) {
			current = stats.NewStats(account)
			err = nil
		}
		if err != nil {
			return err
		}

		changed, write, err := change(ctx, current)
		if err != nil || !write {
			return err
		}
		next := changed.TakeSnapshot()
		missions, err := json.Marshal(missionsOf(next.MissionsByKind))
		if err != nil {
			return fmt.Errorf("failed to write the missions by kind: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stats (`+statsColumns+`)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29)
			ON CONFLICT (account_id) DO UPDATE SET
				tiles_taken = excluded.tiles_taken,
				streak_current = excluded.streak_current,
				streak_best = excluded.streak_best,
				streak_last_day = excluded.streak_last_day,
				messages_sent = excluded.messages_sent,
				bombs_dropped = excluded.bombs_dropped,
				tiles_fortified = excluded.tiles_fortified,
				bonuses_claimed = excluded.bonuses_claimed,
				right_answers = excluded.right_answers,
				missions_done = excluded.missions_done,
				counted_takes_below = excluded.counted_takes_below,
				counted_bombs_below = excluded.counted_bombs_below,
				counted_fortifies_below = excluded.counted_fortifies_below,
				counted_messages_until = excluded.counted_messages_until,
				counted_bonuses_until = excluded.counted_bonuses_until,
				counted_answers_until = excluded.counted_answers_until,
				counted_takes_below_index = excluded.counted_takes_below_index,
				days_played = excluded.days_played,
				missions_by_kind = excluded.missions_by_kind,
				forgiven_days = excluded.forgiven_days,
				fish_fried = excluded.fish_fried,
				freezes_held = excluded.freezes_held,
				frozen_days = excluded.frozen_days,
				freeze_grants = excluded.freeze_grants,
				streak_lost_on = excluded.streak_lost_on,
				streak_lost_last_day = excluded.streak_lost_last_day,
				streak_lost_days = excluded.streak_lost_days,
				void_strikes = excluded.void_strikes
		`, uuid.UUID(account), int64(next.TilesTaken), //nolint:gosec // counted an act at a time: never past int64.
			int64(next.Streak.Days()), int64(next.StreakBest), nullableDay(next.Streak.LastDay()),
			int64(next.MessagesSent), int64(next.BombsDropped), int64(next.TilesFortified), //nolint:gosec // as above.
			int64(next.BonusesClaimed), int64(next.RightAnswers), int64(next.MissionsDone), //nolint:gosec // as above.
			int64(next.Counted.TakesBelow.Position), int64(next.Counted.BombsBelow), int64(next.Counted.FortifiesBelow), //nolint:gosec // ledger positions fit in int64.
			nullableTime(next.Counted.MessagesUntil), nullableTime(next.Counted.BonusesUntil),
			nullableTime(next.Counted.AnswersUntil), int64(next.Counted.TakesBelow.Index),
			int64(next.DaysPlayed), missions, pq.Array(dayStrings(next.ForgivenDays)), //nolint:gosec // one a day: never past int64.
			int64(next.FishFried), //nolint:gosec // 190 billion a bomb at most: never past int64.
			int64(next.FreezesHeld), pq.Array(dayStrings(next.FrozenDays)), pq.Array(grantStrings(next.FreezeGrants)),
			nullableDay(next.Lost.On), nullableDay(next.Lost.Streak.LastDay()), int64(next.Lost.Streak.Days()),
			next.VoidStrikes); err != nil {
			return fmt.Errorf("failed to save the stats: %w", err)
		}
		return nil
	})
}

func (s *Store) StatsAfter(ctx context.Context, after accounts.AccountID, limit int) ([]stats.Stats, error) {
	rows, err := s.db.On(ctx).QueryContext(ctx, `
		SELECT `+statsColumns+` FROM stats
		WHERE account_id > $1 ORDER BY account_id LIMIT $2
	`, uuid.UUID(after), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to read a page of stats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var page []stats.Stats
	for rows.Next() {
		stats, err := statsOf(rows)
		if err != nil {
			return nil, err
		}
		page = append(page, stats)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read a page of stats: %w", err)
	}
	return page, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func statsOf(row scanner) (stats.Stats, error) {
	var (
		account                                                                            uuid.UUID
		tiles, current, best, played, messages, bombs, fortified, claimed, right, missions int64
		fish                                                                               int64
		voidStrikes                                                                        uint64
		takesPosition, takesIndex, bombsBelow, fortifiesBelow                              int64
		lastDay, messagesUntil, bonusesUntil, answersUntil                                 sql.NullTime
		byKind                                                                             []byte
		forgiven, frozen, grants                                                           pq.StringArray
		freezes                                                                            int64
		lostOn, lostLast                                                                   sql.NullTime
		lostDays                                                                           uint32
	)
	err := row.Scan(&account, &tiles, &current, &best, &lastDay, &messages, &bombs, &fortified, &claimed, &right, &missions,
		&takesPosition, &bombsBelow, &fortifiesBelow, &messagesUntil, &bonusesUntil, &answersUntil, &takesIndex, &played,
		&byKind, &forgiven, &fish, &freezes, &frozen, &grants, &lostOn, &lostLast, &lostDays, &voidStrikes)
	if errors.Is(err, sql.ErrNoRows) {
		return stats.Stats{}, stats.ErrNoStats
	}
	if err != nil {
		return stats.Stats{}, fmt.Errorf("failed to read the stats: %w", err)
	}
	forgivenDays, err := daysOf(forgiven)
	if err != nil {
		return stats.Stats{}, err
	}
	frozenDays, err := daysOf(frozen)
	if err != nil {
		return stats.Stats{}, err
	}
	var tallies map[string]tally
	if err := json.Unmarshal(byKind, &tallies); err != nil {
		return stats.Stats{}, fmt.Errorf("failed to read the missions by kind: %w", err)
	}

	takesBelow := stats.TakeMark{Position: uint64(takesPosition), Index: uint32(takesIndex)} //nolint:gosec // every mark has a CHECK (>= 0).
	var day stats.Day
	if lastDay.Valid {
		day = stats.DayOf(lastDay.Time)
	}
	return stats.StatsSnapshot{
		Account:        accounts.AccountID(account),
		TilesTaken:     uint64(tiles),                        //nolint:gosec // every counter has a CHECK (>= 0).
		Streak:         stats.StreakOf(uint32(current), day), //nolint:gosec // as above, and one a day.
		Lost:           stats.StreakLoss{On: stats.DayOf(lostOn.Time), Streak: stats.StreakOf(lostDays, stats.DayOf(lostLast.Time))},
		StreakBest:     uint32(best),     //nolint:gosec // as above.
		DaysPlayed:     uint64(played),   //nolint:gosec // as above.
		MessagesSent:   uint64(messages), //nolint:gosec // as above.
		BombsDropped:   uint64(bombs),    //nolint:gosec // as above.
		FishFried:      uint64(fish),     //nolint:gosec // as above.
		VoidStrikes:    voidStrikes,
		TilesFortified: uint64(fortified), //nolint:gosec // as above.
		BonusesClaimed: uint64(claimed),   //nolint:gosec // as above.
		RightAnswers:   uint64(right),     //nolint:gosec // as above.
		MissionsDone:   uint64(missions),  //nolint:gosec // as above.
		MissionsByKind: talliesOf(tallies),
		ForgivenDays:   forgivenDays,
		FreezesHeld:    uint32(freezes), //nolint:gosec // as above, and capped by the rules.
		FrozenDays:     frozenDays,
		FreezeGrants:   grantIDsOf(grants),
		Counted: stats.Counted{
			TakesBelow:     takesBelow,
			BombsBelow:     uint64(bombsBelow),     //nolint:gosec // as above.
			FortifiesBelow: uint64(fortifiesBelow), //nolint:gosec // as above.
			MessagesUntil:  timeOf(messagesUntil),
			BonusesUntil:   timeOf(bonusesUntil),
			AnswersUntil:   timeOf(answersUntil),
		},
	}.Restore(), nil
}

// tally is a kind's missions as missions_by_kind keeps them, under the kind's name.
type tally struct {
	Done  uint64 `json:"done"`
	Goals uint64 `json:"goals"`
}

func missionsOf(tallies map[stats.MissionKind]stats.MissionTally) map[string]tally {
	kept := make(map[string]tally, len(tallies))
	for kind, done := range tallies {
		kept[string(kind)] = tally{Done: done.Done, Goals: done.Goals}
	}
	return kept
}

func talliesOf(kept map[string]tally) map[stats.MissionKind]stats.MissionTally {
	tallies := make(map[stats.MissionKind]stats.MissionTally, len(kept))
	for kind, done := range kept {
		tallies[stats.MissionKind(kind)] = stats.MissionTally{Done: done.Done, Goals: done.Goals}
	}
	return tallies
}

func dayStrings(days []stats.Day) []string {
	kept := make([]string, 0, len(days))
	for _, day := range days {
		kept = append(kept, day.String())
	}
	return kept
}

func daysOf(kept []string) ([]stats.Day, error) {
	days := make([]stats.Day, 0, len(kept))
	for _, value := range kept {
		day, err := stats.DayFrom(value)
		if err != nil {
			return nil, fmt.Errorf("failed to read a day kept on the streak: %w", err)
		}
		days = append(days, day)
	}
	return days, nil
}

func grantStrings(grants []stats.FreezeGrantID) []string {
	kept := make([]string, 0, len(grants))
	for _, grant := range grants {
		kept = append(kept, string(grant))
	}
	return kept
}

func grantIDsOf(kept []string) []stats.FreezeGrantID {
	grants := make([]stats.FreezeGrantID, 0, len(kept))
	for _, grant := range kept {
		grants = append(grants, stats.FreezeGrantID(grant))
	}
	return grants
}

func timeOf(at sql.NullTime) time.Time {
	if !at.Valid {
		return time.Time{}
	}
	return at.Time.UTC()
}

func nullableDay(day stats.Day) sql.NullString {
	return sql.NullString{String: day.String(), Valid: !day.Empty()}
}

func nullableTime(at time.Time) sql.NullTime {
	return sql.NullTime{Time: at.UTC(), Valid: !at.IsZero()}
}

func (s *Store) Forget(ctx context.Context, account accounts.AccountID) error {
	if _, err := s.db.On(ctx).ExecContext(ctx, `DELETE FROM stats WHERE account_id = $1`, uuid.UUID(account)); err != nil {
		return fmt.Errorf("failed to forget the account's stats: %w", err)
	}
	return nil
}
