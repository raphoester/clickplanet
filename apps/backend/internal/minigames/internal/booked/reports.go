package booked

import (
	"errors"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/minigame"
	"github.com/raphoester/clickplanet.lol-backend/internal/minigames/internal/records"
)

var (
	ErrInvalidStats = errors.New("the match statistics are out of range")
	ErrNoReport     = errors.New("no report is due from this pilot for this match")
)

type Seat struct {
	Game    records.Kind
	Country minigame.Country
}

type recentMatch struct {
	until      time.Time
	unreported map[minigame.AccountID]Seat
}

type MatchStats struct {
	NetworkCountry                                             string
	RTTP50Ms, RTTP95Ms                                         uint32
	TickGapP50Ms, TickGapP95Ms, TickGapMaxMs                   uint32
	TickGapsOver100Ms, TickGapsOver250Ms                       uint32
	Corrections, Knocks                                        uint32
	CorrectionP50Tiles, CorrectionP95Tiles, CorrectionMaxTiles float64
	ExtrapolatedShare, FrozenShare                             float64
	FPSP50, FPSP5, FramesOver50Ms                              uint32
	PlayedSeconds, HiddenSeconds                               float64
	Touch                                                      bool
}

func (s MatchStats) valid() bool {
	const (
		maxSeconds = 300
		maxMs      = maxSeconds * 1000
		maxTicks   = maxSeconds * 30
	)
	return s.RTTP50Ms <= s.RTTP95Ms && s.RTTP95Ms <= maxMs &&
		s.TickGapP50Ms <= s.TickGapP95Ms && s.TickGapP95Ms <= s.TickGapMaxMs && s.TickGapMaxMs <= maxMs &&
		s.TickGapsOver250Ms <= s.TickGapsOver100Ms && s.TickGapsOver100Ms <= maxTicks &&
		s.Corrections <= maxTicks && s.Knocks <= maxTicks &&
		0 <= s.CorrectionP50Tiles && s.CorrectionP50Tiles <= s.CorrectionP95Tiles && s.CorrectionP95Tiles <= s.CorrectionMaxTiles && s.CorrectionMaxTiles <= 1000 &&
		0 <= s.ExtrapolatedShare && s.ExtrapolatedShare <= 1 && 0 <= s.FrozenShare && s.FrozenShare <= 1 &&
		s.FPSP5 <= s.FPSP50 && s.FPSP50 <= 1000 && s.FramesOver50Ms <= maxMs/50 &&
		0 <= s.HiddenSeconds && s.HiddenSeconds <= s.PlayedSeconds && s.PlayedSeconds <= maxSeconds
}

func (b *Booked) openReports(r *run) {
	seats := make(map[minigame.AccountID]Seat)
	for _, team := range r.setup.Teams {
		for _, player := range team.Players {
			seats[player] = Seat{Game: r.game.Kind, Country: team.Country}
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	r.unreported = seats
}

func (b *Booked) Report(match minigame.MatchID, pilot minigame.AccountID, stats MatchStats) (Seat, error) {
	if !stats.valid() {
		return Seat{}, ErrInvalidStats
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	var seats map[minigame.AccountID]Seat
	if r := b.running[match]; r != nil {
		seats = r.unreported
	} else if m, ok := b.recent[match]; ok && b.clock.Now().Before(m.until) {
		seats = m.unreported
	}
	seat, ok := seats[pilot]
	if !ok {
		return Seat{}, ErrNoReport
	}
	delete(seats, pilot)
	if len(seats) == 0 {
		delete(b.recent, match)
	}
	return seat, nil
}
