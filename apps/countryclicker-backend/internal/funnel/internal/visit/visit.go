// Package visit is what the funnel keeps of a guest's visits: where it came from, that its page is open, and the steps
// it reached in a match.
package visit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrTooLong = errors.New("an arrival's field is too long")

const (
	maxHost   = 253
	maxSource = 16
)

type Arrival struct {
	Guest    uuid.UUID
	At       time.Time
	Host     string
	Source   string
	Referrer string
}

// NewArrival trims what the page sent, and refuses what no real visit sends.
func NewArrival(guest uuid.UUID, at time.Time, host, source, referrer string) (Arrival, error) {
	a := Arrival{
		Guest:    guest,
		At:       at,
		Host:     strings.ToLower(strings.TrimSpace(host)),
		Source:   strings.TrimSpace(source),
		Referrer: strings.ToLower(strings.TrimSpace(referrer)),
	}
	if len(a.Host) > maxHost || len(a.Referrer) > maxHost || len(a.Source) > maxSource {
		return Arrival{}, fmt.Errorf("%w: host %d, source %d, referrer %d bytes",
			ErrTooLong, len(a.Host), len(a.Source), len(a.Referrer))
	}
	return a, nil
}

type Step string

const (
	FirstClick    Step = "first_click"
	TenClicks     Step = "ten_clicks"
	MatchStarted  Step = "match_started"
	MatchFinished Step = "match_finished"
	// A press on Rematch, kept with the match that ended.
	Rematched Step = "rematch"
	// A rematch's match starts.
	RematchStarted Step = "rematch_started"
	// The guest's first bomb in the match.
	BombDropped Step = "bomb_dropped"
	// The guest's nation went out: wiped out or knocked out.
	KnockedOut Step = "knocked_out"
	// The match ended at once, one nation standing alone: a match without it ran its time.
	EndedLastStanding Step = "ended_last_standing"
	// The guest's first chat message in the match: in its lobby, while it plays or under its result.
	ChatMessage Step = "chat_message"
	// The room's owner held its countdown.
	StoppedCountdown Step = "stopped_countdown"
	// The room's owner ran its countdown again.
	RestartedCountdown Step = "restarted_countdown"
	// The room's owner started the match before its countdown's end.
	StartedNow Step = "started_now"
	// The room's owner changed the settings of its next match.
	ChangedSettings Step = "changed_settings"
	// The guest's first box looted in the match.
	BoxLooted Step = "box_looted"
	// The guest's first spread, enclosure, virus, shield and refill in the match; a bomb is bomb_dropped.
	SpreadUsed   Step = "spread_used"
	EncloseUsed  Step = "enclose_used"
	VirusUsed    Step = "virus_used"
	ShieldPlaced Step = "shield_placed"
	RefillUsed   Step = "refill_used"
)

// Reached is a guest's step in one match.
type Reached struct {
	Guest uuid.UUID
	Step  Step
	Match uuid.UUID
	// The guests in the match: 1 for a match against bots alone.
	Humans int
	At     time.Time
}

// Played is the board a match started on: once a match.
type Played struct {
	Match uuid.UUID
	Board string
	At    time.Time
}

type Store interface {
	Arrive(ctx context.Context, arrival Arrival) error
	Beat(ctx context.Context, guest uuid.UUID, at time.Time) error
	// Reach keeps each step once: a step kept already is skipped.
	Reach(ctx context.Context, steps []Reached) error
	// Play keeps each match's board once: a match kept already is skipped.
	Play(ctx context.Context, played []Played) error
}
