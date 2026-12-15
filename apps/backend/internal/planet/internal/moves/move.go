package moves

import (
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/allegiances"
)

var ErrInvalidMove = errors.New("not a seasonal move")

type Progress string

const (
	Pending Progress = "pending"
	Applied Progress = "applied"
	Dropped Progress = "dropped"
)

type Move struct {
	account  AccountID
	season   string
	flag     string
	scope    string
	at       time.Time
	until    time.Time
	progress Progress
}

// A move asked in the last seconds before the close still lands: the runner takes it within a second.
const lateRepaint = time.Minute

const (
	AnswerTime = 4 * time.Second
	lateCommit = time.Second
)

func (s Status) Spent(account AccountID, flag, scope string) (Move, error) {
	if s.State != Available || s.ClosesAt.IsZero() {
		return Move{}, ErrUnavailable
	}
	return Snapshot{
		Account: account, Season: s.Window.Season, Flag: flag, Scope: scope, At: s.DecidedAt, Until: s.ClosesAt.Add(lateRepaint),
		Progress: Pending,
	}.Restore()
}

// The last hour before scoring takes no move, and a later repaint could land on the next season's map.
func (m Move) Overdue(now time.Time) bool {
	return !now.Before(m.until)
}

// A play begun before this may have read the old flag: the answer commits within AnswerTime, or just after it.
func (m Move) StalePlaysBefore() time.Time {
	return m.at.Add(AnswerTime + lateCommit)
}

func (m Move) Pledged(a allegiances.Allegiance) allegiances.Allegiance {
	return a.Moved(m.flag, m.at)
}

func (m Move) Applied() Move {
	return m.ended(Applied)
}

func (m Move) Dropped() Move {
	return m.ended(Dropped)
}

func (m Move) ended(progress Progress) Move {
	m.progress, m.scope = progress, ""
	return m
}

func (m Move) TakeSnapshot() Snapshot {
	return Snapshot{
		Account: m.account, Season: m.season, Flag: m.flag, Scope: m.scope, At: m.at, Until: m.until, Progress: m.progress,
	}
}

type Snapshot struct {
	Account  AccountID
	Season   string
	Flag     string
	Scope    string
	At       time.Time
	Until    time.Time
	Progress Progress
}

func (s Snapshot) Restore() (Move, error) {
	switch {
	case s.Account == (AccountID{}), s.Season == "", s.Flag == "", s.At.IsZero():
		return Move{}, fmt.Errorf("%w: account %s, season %q, flag %q at %s", ErrInvalidMove, s.Account, s.Season, s.Flag, s.At)
	case s.Progress == Pending && s.Until.IsZero():
		return Move{}, fmt.Errorf("%w: the move of %s waits with no deadline", ErrInvalidMove, s.Account)
	}
	switch s.Progress {
	case Pending, Applied, Dropped:
	default:
		return Move{}, fmt.Errorf("%w: progress %q", ErrInvalidMove, s.Progress)
	}
	return Move{
		account: s.Account, season: s.Season, flag: s.Flag, scope: s.Scope, at: s.At, until: s.Until, progress: s.Progress,
	}, nil
}
