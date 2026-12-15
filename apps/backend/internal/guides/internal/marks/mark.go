package marks

import (
	"errors"
	"fmt"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type AccountID = cpsession.AccountID

type Guide string

const (
	Leaderboard      Guide = "leaderboard"
	Fortify          Guide = "fortify"
	BonusWon         Guide = "bonus_won"
	BonusUsed        Guide = "bonus_used"
	RecruiterWelcome Guide = "recruiter_welcome"
	Mission          Guide = "mission"
	Battle           Guide = "battle"
	BattleTeaser     Guide = "battle_teaser"
	Round            Guide = "round"
	Streak           Guide = "streak"
	StreakFreeze     Guide = "streak_freeze"
	WorldGrew        Guide = "world_grew"
	Clip             Guide = "clip"
	FlagPlayed       Guide = "flag_played"
	VideoLoss        Guide = "video_loss"
	FlagSubmission   Guide = "flag_submission"
	FlagRow          Guide = "flag_row"
	Clash            Guide = "clash"
	LoopClash        Guide = "loop_clash"
	FlagClash        Guide = "flag_clash"
)

type Key string

type Mark struct {
	Guide Guide
	Key   Key
	At    time.Time
}

const (
	maxKeyBytes = 200
	MaxMarks    = 500
	// The newest marks of a guide an account keeps: a guide reads only the last few things it showed.
	Kept = 50
)

var (
	ErrInvalidKey    = errors.New("a mark's key is 1 to 200 bytes")
	ErrInvalidTime   = errors.New("a mark's time is between the years 2000 and 3000")
	ErrTooManyMarks  = errors.New("at most 500 marks at once")
	earliest, latest = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC)
)

func MarkOf(guide Guide, key string, at time.Time) (Mark, error) {
	if key == "" || len(key) > maxKeyBytes {
		return Mark{}, fmt.Errorf("%w: %d bytes", ErrInvalidKey, len(key))
	}
	if at.Before(earliest) || !at.Before(latest) {
		return Mark{}, fmt.Errorf("%w: %s", ErrInvalidTime, at)
	}
	return Mark{Guide: guide, Key: Key(key), At: at.UTC()}, nil
}
