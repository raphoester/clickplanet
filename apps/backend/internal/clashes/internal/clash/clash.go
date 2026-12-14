package clash

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	ErrNotFound         = errors.New("no such clash")
	ErrNotOpen          = errors.New("the clash is not open")
	ErrKicked           = errors.New("the player was kicked from this clash")
	ErrNotSeated        = errors.New("the player is not in this clash")
	ErrNotOrganiser     = errors.New("only the clash's organiser does that")
	ErrOrganiserStays   = errors.New("the organiser cannot kick itself")
	ErrNoFlag           = errors.New("the player plays for no flag")
	ErrCountryFull      = errors.New("the country's seats are all taken")
	ErrTooManyCountries = errors.New("the clash holds as many countries as it may")
	ErrInvalidBet       = errors.New("this bet cannot be placed")
	ErrOtherBoard       = fmt.Errorf("%w: its tile is not on the clash's board", ErrInvalidBet)
	ErrTeamSize         = errors.New("this team size cannot play")
	ErrTooFewCountries  = errors.New("a clash needs at least two countries")
	ErrUnevenTeams      = errors.New("every country needs the clash's team size")
	ErrNotReady         = errors.New("every player must be ready")
	ErrShortBet         = errors.New("the player holds fewer tiles than its bet")
	ErrSettling         = errors.New("the clash's tiles are moving: it cannot be cancelled")
	ErrOver             = errors.New("the clash is over")
	ErrNotOver          = errors.New("the clash is not over")
	ErrWrongPhase       = errors.New("the clash is not in the phase this step needs")
	ErrRanking          = errors.New("the minigame's ranking does not name the clash's countries")
	ErrBusy             = errors.New("the player is in a clash that is locked or plays")
	ErrPlanetRefused    = errors.New("planet refused for good")
	ErrMatchRefused     = errors.New("the minigame refused the match")
	ErrMatchLost        = errors.New("the minigame has no such match: it failed, or the server restarted")
)

type Bet struct {
	// 0 for none: a bet of 0 needs none.
	Epicentre TileID
	Count     uint32
}

type Player struct {
	Account AccountID
	Country Country
	// Its level when it sat, for the page's badge.
	Level uint32
	Bet   Bet
	// The tiles its bet would lock, the nearest its epicentre first: picked when the bet was set, and again at the lock.
	Stake []TileID
	Ready bool
	// It held fewer tiles than its bet when the bet was set or at the last lock: its stake holds what it held.
	Short bool
	// Its player saw the clash's end, or left before it.
	ResultSeen bool
}

// The lock of a bet's tiles in one lock round. It is kept before planet is asked, so a lock planet made and the module
// never heard of is still given back.
type BetLock struct {
	Lock    LockID
	Account AccountID
	Round   uint32
	Tiles   []TileID
	Locked  bool
	Freed   bool
}

// The tiles a winner takes.
type Award struct {
	Account AccountID
	Tiles   []TileID
}

// The tiles a loser gave a winner.
type Gift struct {
	From  AccountID
	To    AccountID
	Tiles uint32
}

type Outcome struct {
	Account AccountID
	Won     uint32
	Lost    uint32
}

type Team struct {
	Country Country
	Players []AccountID
}

type Snapshot struct {
	ID        ID
	Version   uint64
	Organiser AccountID
	Board     string
	Province  uint32
	Centre    TileID
	TeamSize  uint32
	Phase     Phase
	// Counts the locks: a bet falling short opens the clash again for a new round.
	Round   uint32
	Players []Player
	Kicked  []AccountID
	Locks   []BetLock
	// The clash was cancelled while its match might play: the minigame is told to stop it before the bets unlock.
	StopMatch bool
	OpenedAt  time.Time
	LockedAt  *time.Time
	StartsAt  *time.Time
	EndedAt   *time.Time
	Cancel    CancelReason
	Ranking   []Country
	Awards    []Award
	Gifts     []Gift
}

type Clash struct {
	state Snapshot
	facts []Fact
}

func ClashOf(snapshot Snapshot) *Clash {
	return &Clash{state: clone(snapshot)}
}

func (l *Clash) Snapshot() Snapshot { return clone(l.state) }

// Facts are the changes made since the clash was read, in order.
func (l *Clash) Facts() []Fact { return slices.Clone(l.facts) }

func Open(
	id ID, organiser AccountID, country Country, level uint32, region Region, teamSize, count uint32, held []TileID,
	rules Rules, now time.Time,
) (*Clash, error) {
	if err := rules.checkRegion(region); err != nil {
		return nil, err
	}
	if teamSize == 0 || teamSize > rules.mostTeamSize {
		return nil, fmt.Errorf("%w: %d, 1 to %d", ErrTeamSize, teamSize, rules.mostTeamSize)
	}
	if count > rules.mostBet {
		return nil, fmt.Errorf("%w: %d tiles, at most %d", ErrInvalidBet, count, rules.mostBet)
	}
	if country == "" {
		return nil, ErrNoFlag
	}
	tiles, short := stake(held, count)
	l := &Clash{state: Snapshot{
		ID: id, Version: 1, Organiser: organiser, Board: region.Board, Province: region.Province, Centre: region.Centre,
		TeamSize: teamSize, Phase: PhaseOpen, OpenedAt: now,
		Players: []Player{{
			Account: organiser, Country: country, Level: level, Bet: Bet{Epicentre: region.Centre, Count: count},
			Stake: tiles, Short: short,
		}},
	}}
	l.facts = append(l.facts, Opened{Clash: l.Snapshot()})
	return l, nil
}

// Seats: the account plays in the clash.
func (l *Clash) Seats(account AccountID) bool { return l.seat(account) >= 0 }

func (l *Clash) Join(account AccountID, country Country, level uint32, rules Rules) error {
	switch {
	case l.state.Phase != PhaseOpen:
		return ErrNotOpen
	case slices.Contains(l.state.Kicked, account):
		return ErrKicked
	case l.seat(account) >= 0:
		return nil
	case country == "":
		return ErrNoFlag
	}
	seats := l.seats(country)
	if seats >= l.state.TeamSize {
		return fmt.Errorf("%w: %s", ErrCountryFull, country)
	}
	if seats == 0 && uint32(len(l.countries())) >= rules.mostCountries { //nolint:gosec // a few countries.
		return fmt.Errorf("%w: %d", ErrTooManyCountries, rules.mostCountries)
	}
	l.touch()
	l.state.Players = append(l.state.Players, Player{Account: account, Country: country, Level: level, Stake: []TileID{}})
	l.facts = append(l.facts, Joined{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Country: country, Level: level,
	})
	l.clearReady()
	return nil
}

// Leave takes the player out of an open clash: the clash it was ready for changed, so no one is ready. The organiser
// leaving cancels it.
func (l *Clash) Leave(account AccountID, now time.Time) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.touch()
	l.facts = append(l.facts, Left{Clash: l.state.ID, Version: l.state.Version, Account: account, Reason: LeftByChoice})
	if account == l.state.Organiser {
		l.state.Players[at].ResultSeen = true
		return l.Cancel(OrganiserLeft, now)
	}
	l.state.Players = slices.Delete(l.state.Players, at, at+1)
	l.clearReady()
	return nil
}

// Epicentre is the epicentre a bet of the account is placed around: the region's centre for the organiser.
func (l *Clash) Epicentre(account AccountID, bet Bet) TileID {
	if account == l.state.Organiser {
		return l.state.Centre
	}
	return bet.Epicentre
}

// SetBet sets the player's bet; board is the one its epicentre is on, held the player's tiles the nearest it first.
func (l *Clash) SetBet(account AccountID, bet Bet, board string, held []TileID, rules Rules) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	if bet.Count > rules.mostBet {
		return fmt.Errorf("%w: %d tiles, at most %d", ErrInvalidBet, bet.Count, rules.mostBet)
	}
	if account == l.state.Organiser {
		if bet.Epicentre != 0 && bet.Epicentre != l.state.Centre {
			return fmt.Errorf("%w: the organiser's bet is around the region's centre, tile %d", ErrInvalidBet, l.state.Centre)
		}
		bet.Epicentre = l.state.Centre
	}
	if bet.Count > 0 && bet.Epicentre == 0 {
		return fmt.Errorf("%w: a bet of tiles names its epicentre", ErrInvalidBet)
	}
	if bet.Epicentre != l.state.Centre && bet.Epicentre != 0 && board != l.state.Board {
		return fmt.Errorf("%w: tile %d, board %s", ErrOtherBoard, bet.Epicentre, l.state.Board)
	}
	player := &l.state.Players[at]
	tiles, short := stake(held, bet.Count)
	if player.Bet == bet && player.Short == short && slices.Equal(player.Stake, tiles) {
		return nil
	}
	l.touch()
	player.Bet, player.Stake, player.Short = bet, tiles, short
	l.facts = append(l.facts, BetChanged{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Bet: bet, Stake: slices.Clone(tiles), Short: short,
	})
	l.clearReady()
	return nil
}

// Restake picks the player's stake again from held, its tiles now the nearest its epicentre first: the tiles it lost
// or took since its bet was set. The bet does not change, so no ready mark is cleared.
func (l *Clash) Restake(account AccountID, held []TileID) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	player := &l.state.Players[at]
	tiles, short := stake(held, player.Bet.Count)
	if player.Short == short && slices.Equal(player.Stake, tiles) {
		return nil
	}
	l.touch()
	player.Stake, player.Short = tiles, short
	l.facts = append(l.facts, BetChanged{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Bet: player.Bet, Stake: slices.Clone(tiles),
		Short: short,
	})
	return nil
}

// MarkReady: the player is ready for the clash as it is, a bet it holds the tiles of.
func (l *Clash) MarkReady(account AccountID) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	if l.state.Players[at].Short {
		return fmt.Errorf("%w: %d of %d", ErrShortBet, len(l.state.Players[at].Stake), l.state.Players[at].Bet.Count)
	}
	if l.state.Players[at].Ready {
		return nil
	}
	l.touch()
	l.state.Players[at].Ready = true
	l.facts = append(l.facts, ReadyMarked{Clash: l.state.ID, Version: l.state.Version, Account: account})
	return nil
}

func (l *Clash) Kick(by, account AccountID) error {
	switch {
	case l.state.Phase != PhaseOpen:
		return ErrNotOpen
	case by != l.state.Organiser:
		return ErrNotOrganiser
	case account == l.state.Organiser:
		return ErrOrganiserStays
	case slices.Contains(l.state.Kicked, account):
		return nil
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.touch()
	l.state.Players = slices.Delete(l.state.Players, at, at+1)
	l.state.Kicked = append(l.state.Kicked, account)
	l.facts = append(l.facts, Kicked{Clash: l.state.ID, Version: l.state.Version, Account: account})
	l.clearReady()
	return nil
}

// Lock closes the clash to joins and leaves; the reconciler then locks each bet's tiles.
func (l *Clash) Lock(by AccountID) error {
	switch {
	case l.state.Phase != PhaseOpen:
		return ErrNotOpen
	case by != l.state.Organiser:
		return ErrNotOrganiser
	case len(l.countries()) < 2:
		return ErrTooFewCountries
	}
	for _, country := range l.countries() {
		if l.seats(country) != l.state.TeamSize {
			return fmt.Errorf("%w: %s", ErrUnevenTeams, country)
		}
	}
	for _, player := range l.state.Players {
		if !player.Ready {
			return fmt.Errorf("%w: %s", ErrNotReady, player.Account)
		}
	}
	l.touch()
	l.state.Phase = PhaseLocking
	l.state.Round++
	l.facts = append(l.facts, LockingStarted{Clash: l.state.ID, Version: l.state.Version})
	return nil
}

// Unheld are the bets of the round with no lock confirmed yet, each with its lock if one was kept.
func (l *Clash) Unheld() []Player {
	var unheld []Player
	for _, player := range l.state.Players {
		if player.Bet.Count == 0 {
			continue
		}
		if held, ok := l.lockOf(player.Account); ok && held.Locked {
			continue
		}
		unheld = append(unheld, player)
	}
	return unheld
}

// LockOf is the player's lock of the round.
func (l *Clash) LockOf(account AccountID) (BetLock, bool) {
	held, ok := l.lockOf(account)
	if !ok {
		return BetLock{}, false
	}
	held.Tiles = slices.Clone(held.Tiles)
	return *held, true
}

// Hold keeps the lock planet is about to be asked for.
func (l *Clash) Hold(account AccountID, lock LockID, tiles []TileID) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	if _, ok := l.lockOf(account); ok {
		return nil
	}
	if uint32(len(tiles)) != l.state.Players[at].Bet.Count { //nolint:gosec // at most a bet.
		return fmt.Errorf("%w: %d tiles held for a bet of %d", ErrInvalidBet, len(tiles), l.state.Players[at].Bet.Count)
	}
	l.state.Locks = append(l.state.Locks, BetLock{
		Lock: lock, Account: account, Round: l.state.Round, Tiles: slices.Clone(tiles),
	})
	l.state.Players[at].Stake, l.state.Players[at].Short = slices.Clone(tiles), false
	return nil
}

// Confirm marks a lock planet made. Once every bet is locked, the clash starts after the rules' delay.
func (l *Clash) Confirm(lock LockID, now time.Time, rules Rules) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	for i := range l.state.Locks {
		if l.state.Locks[i].Lock == lock {
			l.state.Locks[i].Locked = true
		}
	}
	l.Seal(now, rules)
	return nil
}

// Seal ends the locking once every bet is locked.
func (l *Clash) Seal(now time.Time, rules Rules) bool {
	if l.state.Phase != PhaseLocking || len(l.Unheld()) > 0 {
		return false
	}
	startsAt := now.Add(rules.startDelay)
	l.touch()
	l.state.Phase = PhaseLocked
	l.state.LockedAt, l.state.StartsAt = &now, &startsAt
	stakes := make([]Stake, 0, len(l.state.Players))
	for _, player := range l.state.Players {
		stakes = append(stakes, Stake{Account: player.Account, Tiles: append([]TileID{}, player.Stake...)})
	}
	l.facts = append(l.facts, LockingDone{
		Clash: l.state.ID, Version: l.state.Version, StartsAt: startsAt, Stakes: stakes,
	})
	return true
}

// FallShort stops the locking: the player held fewer tiles than its bet, held. Its locks given back, the clash opens
// again.
func (l *Clash) FallShort(account AccountID, held []TileID) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.touch()
	l.state.Phase = PhaseReopening
	tiles, short := stake(held, l.state.Players[at].Bet.Count)
	l.state.Players[at].Stake, l.state.Players[at].Short = tiles, short
	l.facts = append(l.facts, BetShort{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Count: l.state.Players[at].Bet.Count,
		Held: uint32(len(tiles)), Stake: slices.Clone(tiles), //nolint:gosec // fewer than a bet.
	})
	return nil
}

// Repick gives up the player's lock planet refused, its tiles changed hands since the pick, for the tiles held now.
func (l *Clash) Repick(account AccountID, lock LockID, tiles []TileID) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	if held, ok := l.lockOf(account); ok && !held.Locked {
		held.Freed = true
	}
	return l.Hold(account, lock, tiles)
}

// Stop ends the locking: its locks given back, the clash opens again.
func (l *Clash) Stop(reason StopReason) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	l.touch()
	l.stop(reason)
	return nil
}

// Unseat takes out, before the bets are locked, every player whose flag is no longer its seat's: a player plays for
// its flag. flags holds every player's flag now.
func (l *Clash) Unseat(flags map[AccountID]Country, now time.Time) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	var gone []AccountID
	for _, player := range l.state.Players {
		if flags[player.Account] != player.Country {
			gone = append(gone, player.Account)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	l.touch()
	for _, account := range gone {
		l.facts = append(l.facts, Left{
			Clash: l.state.ID, Version: l.state.Version, Account: account, Reason: AllegianceChanged,
		})
	}
	if slices.Contains(gone, l.state.Organiser) {
		for i := range l.state.Players {
			if slices.Contains(gone, l.state.Players[i].Account) {
				l.state.Players[i].ResultSeen = true
			}
		}
		return l.Cancel(OrganiserLeft, now)
	}
	l.state.Players = slices.DeleteFunc(l.state.Players, func(p Player) bool { return slices.Contains(gone, p.Account) })
	l.stop(StoppedAllegiance)
	return nil
}

func (l *Clash) stop(reason StopReason) {
	l.state.Phase = PhaseReopening
	l.facts = append(l.facts, LockingStopped{Clash: l.state.ID, Version: l.state.Version, Reason: reason})
	l.clearReady()
}

// Holding are the locks planet may hold: every lock kept and not given back.
func (l *Clash) Holding() []BetLock {
	var holding []BetLock
	for _, held := range l.state.Locks {
		if !held.Freed {
			held.Tiles = slices.Clone(held.Tiles)
			holding = append(holding, held)
		}
	}
	return holding
}

// Free marks a lock planet gave back.
func (l *Clash) Free(lock LockID) {
	for i := range l.state.Locks {
		if l.state.Locks[i].Lock == lock {
			l.state.Locks[i].Freed = true
		}
	}
}

// MatchStopped: the minigame stopped the clash's match, or never played it.
func (l *Clash) MatchStopped() {
	l.state.StopMatch = false
}

// Release ends a reopening or a cancelling once every lock is given back and the match is stopped.
func (l *Clash) Release(now time.Time) bool {
	if len(l.Holding()) > 0 || l.state.StopMatch {
		return false
	}
	switch l.state.Phase {
	case PhaseReopening:
		l.touch()
		l.state.Phase = PhaseOpen
		l.facts = append(l.facts, Reopened{Clash: l.state.ID, Version: l.state.Version})
		l.clearReady()
		return true
	case PhaseCancelling:
		l.cancelled(now)
		return true
	case PhaseOpen, PhaseLocking, PhaseLocked, PhasePlaying, PhaseSettling, PhaseFinished, PhaseCancelled:
	}
	return false
}

func (l *Clash) cancelled(now time.Time) {
	l.touch()
	l.state.Phase = PhaseCancelled
	l.state.EndedAt = &now
	l.facts = append(l.facts, Cancelled{Clash: l.state.ID, Version: l.state.Version, Reason: l.state.Cancel})
}

// Due: the clash is locked and its clash's time came.
func (l *Clash) Due(now time.Time) bool {
	return l.state.Phase == PhaseLocked && l.state.StartsAt != nil && !now.Before(*l.state.StartsAt)
}

func (l *Clash) Start() error {
	if l.state.Phase != PhaseLocked {
		return ErrWrongPhase
	}
	l.touch()
	l.state.Phase = PhasePlaying
	l.facts = append(l.facts, MatchStarted{Clash: l.state.ID, Version: l.state.Version})
	return nil
}

// Teams are the clash's countries in the order they came, each with its players.
func (l *Clash) Teams() []Team {
	teams := make([]Team, 0, len(l.countries()))
	for _, country := range l.countries() {
		team := Team{Country: country}
		for _, player := range l.state.Players {
			if player.Country == country {
				team.Players = append(team.Players, player.Account)
			}
		}
		teams = append(teams, team)
	}
	return teams
}

// Stakes are the tiles the plan needs on the globe: every locked bet's, and each bet's epicentre.
func (l *Clash) Stakes() []TileID {
	tiles := []TileID{l.state.Centre}
	for _, player := range l.state.Players {
		if player.Bet.Epicentre != 0 {
			tiles = append(tiles, player.Bet.Epicentre)
		}
	}
	for _, held := range l.roundLocks() {
		tiles = append(tiles, held.Tiles...)
	}
	slices.Sort(tiles)
	return slices.Compact(tiles)
}

// Plan reads the minigame's ranking: the first country takes every losing bet, split between its players by their
// bets, each taking the tiles nearest its epicentre; equally when its players bet nothing.
func (l *Clash) Plan(ranking []Country, positions Positions) error {
	if l.state.Phase != PhasePlaying {
		return ErrWrongPhase
	}
	countries := l.countries()
	if !samePlayers(ranking, countries) {
		return fmt.Errorf("%w: %v for %v", ErrRanking, ranking, countries)
	}
	winner := ranking[0]
	var receivers []receiver
	owners := map[TileID]AccountID{}
	var losers []TileID
	for _, player := range l.state.Players {
		if player.Country == winner {
			epicentre := player.Bet.Epicentre
			if epicentre == 0 {
				epicentre = l.state.Centre
			}
			receivers = append(receivers, receiver{account: player.Account, share: player.Bet.Count, epicentre: epicentre})
		}
	}
	for _, held := range l.roundLocks() {
		if l.countryOf(held.Account) == winner {
			continue
		}
		for _, tile := range held.Tiles {
			owners[tile] = held.Account
			losers = append(losers, tile)
		}
	}
	awards, err := newSplit(receivers).divide(positions, losers)
	if err != nil {
		return err
	}
	l.touch()
	l.state.Phase = PhaseSettling
	l.state.Ranking = slices.Clone(ranking)
	l.state.Awards = awards
	l.state.Gifts = giftsOf(awards, owners, l.state.Players)
	l.facts = append(l.facts, Settling{Clash: l.state.ID, Version: l.state.Version, Ranking: slices.Clone(ranking)})
	return nil
}

// Transfer is what planet moves: the winners' awards, under every lock of the round.
func (l *Clash) Transfer() ([]LockID, []Award, Country) {
	locks := make([]LockID, 0, len(l.roundLocks()))
	for _, held := range l.roundLocks() {
		locks = append(locks, held.Lock)
	}
	winner := Country("")
	if len(l.state.Ranking) > 0 {
		winner = l.state.Ranking[0]
	}
	awards := make([]Award, 0, len(l.state.Awards))
	for _, award := range l.state.Awards {
		awards = append(awards, Award{Account: award.Account, Tiles: slices.Clone(award.Tiles)})
	}
	return locks, awards, winner
}

// Finish: planet moved the tiles and freed every lock.
func (l *Clash) Finish(now time.Time) error {
	if l.state.Phase != PhaseSettling {
		return ErrWrongPhase
	}
	l.touch()
	for i := range l.state.Locks {
		l.state.Locks[i].Freed = true
	}
	l.state.Phase = PhaseFinished
	l.state.EndedAt = &now
	l.facts = append(l.facts, Finished{
		Clash: l.state.ID, Version: l.state.Version, Ranking: slices.Clone(l.state.Ranking),
		Outcomes: l.Outcomes(), Gifts: slices.Clone(l.state.Gifts),
	})
	return nil
}

// Cancel stops the clash's match, gives every lock back and moves nothing. A cancel told twice changes nothing.
func (l *Clash) Cancel(reason CancelReason, now time.Time) error {
	switch l.state.Phase {
	case PhaseCancelled, PhaseCancelling:
		return nil
	case PhaseFinished:
		return ErrOver
	case PhaseSettling:
		if reason != PlanetRefused {
			return ErrSettling
		}
	case PhaseLocked, PhasePlaying:
		l.state.StopMatch = true
	case PhaseOpen, PhaseLocking, PhaseReopening:
	}
	l.state.Cancel = reason
	if len(l.Holding()) == 0 && !l.state.StopMatch {
		l.cancelled(now)
		return nil
	}
	l.touch()
	l.state.Phase = PhaseCancelling
	l.facts = append(l.facts, Cancelling{Clash: l.state.ID, Version: l.state.Version, Reason: reason})
	return nil
}

// SeeResult: the player saw how the clash ended. It changes no version: no other player sees it.
func (l *Clash) SeeResult(account AccountID) error {
	if !l.state.Phase.Over() {
		return ErrNotOver
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.state.Players[at].ResultSeen = true
	return nil
}

// Outcomes are the tiles each player won and lost.
func (l *Clash) Outcomes() []Outcome {
	outcomes := make([]Outcome, 0, len(l.state.Players))
	for _, player := range l.state.Players {
		outcome := Outcome{Account: player.Account}
		for _, gift := range l.state.Gifts {
			if gift.To == player.Account {
				outcome.Won += gift.Tiles
			}
			if gift.From == player.Account {
				outcome.Lost += gift.Tiles
			}
		}
		outcomes = append(outcomes, outcome)
	}
	return outcomes
}

func (l *Clash) touch() { l.state.Version++ }

func (l *Clash) clearReady() {
	cleared := false
	for i := range l.state.Players {
		if l.state.Players[i].Ready {
			l.state.Players[i].Ready, cleared = false, true
		}
	}
	if cleared {
		l.facts = append(l.facts, ReadyCleared{Clash: l.state.ID, Version: l.state.Version})
	}
}

func (l *Clash) seat(account AccountID) int {
	return slices.IndexFunc(l.state.Players, func(p Player) bool { return p.Account == account })
}

func (l *Clash) seats(country Country) uint32 {
	seats := uint32(0)
	for _, player := range l.state.Players {
		if player.Country == country {
			seats++
		}
	}
	return seats
}

func (l *Clash) countries() []Country {
	var countries []Country
	for _, player := range l.state.Players {
		if !slices.Contains(countries, player.Country) {
			countries = append(countries, player.Country)
		}
	}
	return countries
}

func (l *Clash) countryOf(account AccountID) Country {
	if at := l.seat(account); at >= 0 {
		return l.state.Players[at].Country
	}
	return ""
}

func (l *Clash) lockOf(account AccountID) (*BetLock, bool) {
	for i := range l.state.Locks {
		held := &l.state.Locks[i]
		if held.Account == account && held.Round == l.state.Round && !held.Freed {
			return &l.state.Locks[i], true
		}
	}
	return nil, false
}

func (l *Clash) roundLocks() []BetLock {
	var locks []BetLock
	for _, held := range l.state.Locks {
		if held.Round == l.state.Round && held.Locked {
			locks = append(locks, held)
		}
	}
	return locks
}

func samePlayers(ranking, countries []Country) bool {
	if len(ranking) != len(countries) {
		return false
	}
	for i, country := range ranking {
		if !slices.Contains(countries, country) || slices.Index(ranking, country) != i {
			return false
		}
	}
	return true
}

func giftsOf(awards []Award, owners map[TileID]AccountID, players []Player) []Gift {
	counts := map[[2]AccountID]uint32{}
	for _, award := range awards {
		for _, tile := range award.Tiles {
			counts[[2]AccountID{owners[tile], award.Account}]++
		}
	}
	var gifts []Gift
	for _, from := range players {
		for _, to := range players {
			if tiles := counts[[2]AccountID{from.Account, to.Account}]; tiles > 0 {
				gifts = append(gifts, Gift{From: from.Account, To: to.Account, Tiles: tiles})
			}
		}
	}
	return gifts
}

// stake is a bet's share of the tiles its player holds, the nearest the epicentre first: short when it holds fewer.
func stake(held []TileID, count uint32) ([]TileID, bool) {
	short := uint32(len(held)) < count //nolint:gosec // a few thousand tiles at most.
	if !short {
		held = held[:count]
	}
	return append([]TileID{}, held...), short
}

func clone(s Snapshot) Snapshot {
	s.Players = slices.Clone(s.Players)
	for i := range s.Players {
		s.Players[i].Stake = slices.Clone(s.Players[i].Stake)
	}
	s.Kicked = slices.Clone(s.Kicked)
	s.Ranking = slices.Clone(s.Ranking)
	s.Gifts = slices.Clone(s.Gifts)
	s.Locks = slices.Clone(s.Locks)
	for i := range s.Locks {
		s.Locks[i].Tiles = slices.Clone(s.Locks[i].Tiles)
	}
	s.Awards = slices.Clone(s.Awards)
	for i := range s.Awards {
		s.Awards[i].Tiles = slices.Clone(s.Awards[i].Tiles)
	}
	return s
}
