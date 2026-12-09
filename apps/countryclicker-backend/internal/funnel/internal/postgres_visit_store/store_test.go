package postgres_visit_store_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/migrations"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/postgres_visit_store"
	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/visit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg"
	"github.com/raphoester/countryclicker-backend/internal/shared/cppg/cppgtest"
)

var server = &cppgtest.Server{}

func TestMain(m *testing.M) {
	server.Run(m)
}

var at = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) (postgres_visit_store.Store, cppg.Conn) {
	t.Helper()
	db := server.CreateDatabase(t).OpenSchema(t, "funnel", migrations.FS)
	return postgres_visit_store.New(db), db
}

func TestOnlyAGuestsFirstArrivalIsFirst(t *testing.T) {
	store, db := open(t)
	guest := uuid.New()
	first := visit.NewArrival(guest, at, "countryclicker.com", "t", "www.tiktok.com")
	again := visit.NewArrival(guest, at.Add(time.Hour), "countryclicker.lol", "", "")

	require.NoError(t, store.Arrive(t.Context(), first))
	require.NoError(t, store.Arrive(t.Context(), again))

	rows, err := db.On(t.Context()).QueryContext(t.Context(), `SELECT host, first FROM arrivals ORDER BY at`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var (
			host    string
			isFirst bool
		)
		require.NoError(t, rows.Scan(&host, &isFirst))
		if isFirst {
			host += " first"
		}
		got = append(got, host)
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, []string{"countryclicker.com first", "countryclicker.lol"}, got)
}

func TestAStepIsKeptOncePerMatch(t *testing.T) {
	store, db := open(t)
	guest, match := uuid.New(), uuid.New()
	step := visit.Reached{Guest: guest, Step: visit.FirstClick, Match: match, Humans: 1, At: at}

	require.NoError(t, store.Reach(t.Context(), []visit.Reached{step, step}))
	require.NoError(t, store.Reach(t.Context(), []visit.Reached{
		step, {Guest: guest, Step: visit.FirstClick, Match: uuid.New(), Humans: 2, At: at},
	}))

	var count int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM steps`).Scan(&count))
	assert.Equal(t, 2, count)
}

func TestAMatchsBoardIsKeptOnce(t *testing.T) {
	store, db := open(t)
	match := uuid.New()

	require.NoError(t, store.Play(t.Context(), []visit.Played{{Match: match, Board: "d150", At: at}}))
	require.NoError(t, store.Play(t.Context(), []visit.Played{
		{Match: match, Board: "d150", At: at}, {Match: uuid.New(), Board: "d100", At: at},
	}))

	var board string
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT board FROM match_boards WHERE match_id = $1`, match).Scan(&board))
	assert.Equal(t, "d150", board)
	var count int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM match_boards`).Scan(&count))
	assert.Equal(t, 2, count)
}

func TestABeatIsKept(t *testing.T) {
	store, db := open(t)

	require.NoError(t, store.Beat(t.Context(), uuid.New(), at))

	var count int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT count(*) FROM beats`).Scan(&count))
	assert.Equal(t, 1, count)
}

func TestThePruneDeletesTheBeatsBeforeItsCutoffAndNothingElse(t *testing.T) {
	store, db := open(t)
	guest := uuid.New()
	require.NoError(t, store.Arrive(t.Context(), visit.NewArrival(guest, at.Add(-40*24*time.Hour), "countryclicker.com", "", "")))
	require.NoError(t, store.Reach(t.Context(), []visit.Reached{
		{Guest: guest, Step: visit.FirstClick, Match: uuid.New(), Humans: 1, At: at.Add(-40 * 24 * time.Hour)},
	}))
	require.NoError(t, store.Beat(t.Context(), guest, at.Add(-40*24*time.Hour)))
	require.NoError(t, store.Beat(t.Context(), guest, at.Add(-30*24*time.Hour)))
	require.NoError(t, store.Beat(t.Context(), guest, at))

	deleted, err := store.DeleteBeatsBefore(t.Context(), at.Add(-30*24*time.Hour))

	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)
	var beats, arrivals, steps int
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(),
		`SELECT (SELECT count(*) FROM beats), (SELECT count(*) FROM arrivals), (SELECT count(*) FROM steps)`,
	).Scan(&beats, &arrivals, &steps))
	assert.Equal(t, []int{2, 1, 1}, []int{beats, arrivals, steps})
}

func TestTheDocsDailyReadRunsAndCountsANewcomer(t *testing.T) {
	store, db := open(t)
	doc, err := os.ReadFile("../../../../docs/funnel.md")
	require.NoError(t, err)
	query := between(t, string(doc), "```sql\n", "```")
	guest, match := uuid.New(), uuid.New()
	require.NoError(t, store.Arrive(t.Context(), visit.NewArrival(guest, at, "countryclicker.com", "t", "")))
	require.NoError(t, store.Beat(t.Context(), guest, at.Add(30*time.Second)))
	require.NoError(t, store.Beat(t.Context(), guest, at.Add(24*time.Hour)))
	require.NoError(t, store.Reach(t.Context(), []visit.Reached{
		{Guest: guest, Step: visit.MatchStarted, Match: match, Humans: 3, At: at},
		{Guest: guest, Step: visit.MatchFinished, Match: match, Humans: 3, At: at.Add(10 * time.Minute)},
		{Guest: guest, Step: visit.Rematched, Match: match, Humans: 3, At: at.Add(10 * time.Minute)},
	}))

	var (
		day                                                            time.Time
		host, source                                                   string
		newcomers                                                      int
		tenClicks, finished, shared, pressed, played, median, cameBack float64
	)
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), query).
		Scan(&day, &host, &source, &newcomers, &tenClicks, &finished, &shared, &pressed, &played, &median, &cameBack))

	assert.Equal(t, []any{"countryclicker.com", "t", 1, 0.0, 1.0, 1.0, 1.0, 0.0, 30.0, 1.0},
		[]any{host, source, newcomers, tenClicks, finished, shared, pressed, played, median, cameBack})
}

func TestTheDocsDailyReadCountsARematchPlayedOnlyAfterAPress(t *testing.T) {
	store, db := open(t)
	doc, err := os.ReadFile("../../../../docs/funnel.md")
	require.NoError(t, err)
	query := strings.TrimSuffix(strings.TrimSpace(between(t, string(doc), "```sql\n", "```")), ";")
	pressed, came := uuid.New(), uuid.New()
	ended, rematch := uuid.New(), uuid.New()
	for _, guest := range []uuid.UUID{pressed, came} {
		require.NoError(t, store.Arrive(t.Context(), visit.NewArrival(guest, at, "countryclicker.com", "", "")))
	}
	require.NoError(t, store.Reach(t.Context(), []visit.Reached{
		{Guest: pressed, Step: visit.Rematched, Match: ended, Humans: 2, At: at},
		{Guest: pressed, Step: visit.RematchStarted, Match: rematch, Humans: 2, At: at.Add(time.Minute)},
		{Guest: came, Step: visit.RematchStarted, Match: rematch, Humans: 2, At: at.Add(time.Minute)},
	}))

	var played float64
	require.NoError(t, db.On(t.Context()).QueryRowContext(t.Context(), `SELECT played_rematch FROM (`+query+`) daily`).
		Scan(&played))

	assert.InDelta(t, 0.5, played, 0.001)
}

func between(t *testing.T, text, open, closing string) string {
	t.Helper()
	start := strings.Index(text, open)
	require.GreaterOrEqual(t, start, 0, "no %q in the doc", open)
	rest := text[start+len(open):]
	end := strings.Index(rest, closing)
	require.GreaterOrEqual(t, end, 0, "no %q after it", closing)
	return rest[:end]
}
