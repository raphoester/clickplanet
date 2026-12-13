package lobby

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	ErrNotFound         = errors.New("no such lobby")
	ErrNotOpen          = errors.New("the lobby is not open")
	ErrKicked           = errors.New("the player was kicked from this lobby")
	ErrNotSeated        = errors.New("the player is not in this lobby")
	ErrNotOrganiser     = errors.New("only the lobby's organiser does that")
	ErrOrganiserStays   = errors.New("the organiser cannot kick itself")
	ErrNoFlag           = errors.New("the player plays for no flag")
	ErrCountryFull      = errors.New("the country's seats are all taken")
	ErrTooManyCountries = errors.New("the lobby holds as many countries as it may")
	ErrInvalidBet       = errors.New("this bet cannot be placed")
	ErrTeamSize         = errors.New("this team size cannot play")
	ErrTooFewCountries  = errors.New("a battle needs at least two countries")
	ErrUnevenTeams      = errors.New("every country needs the lobby's team size")
	ErrNotReady         = errors.New("every player must be ready")
	ErrSettling         = errors.New("the battle's tiles are moving: it cannot be cancelled")
	ErrOver             = errors.New("the battle is over")
	ErrWrongPhase       = errors.New("the lobby is not in the phase this step needs")
	ErrRanking          = errors.New("the minigame's ranking does not name the lobby's countries")
	ErrBusy             = errors.New("the player is in a lobby that is locked or plays")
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
	Bet     Bet
	Ready   bool
	// Its bet's tiles could not be locked at the last lock.
	Short bool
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
	// Counts the locks: a bet falling short opens the lobby again for a new round.
	Round    uint32
	Players  []Player
	Kicked   []AccountID
	Locks    []BetLock
	OpenedAt time.Time
	LockedAt *time.Time
	StartsAt *time.Time
	EndedAt  *time.Time
	Cancel   CancelReason
	Ranking  []Country
	Awards   []Award
	Gifts    []Gift
}

type Lobby struct {
	state Snapshot
	facts []Fact
}

func LobbyOf(snapshot Snapshot) *Lobby {
	return &Lobby{state: clone(snapshot)}
}

func (l *Lobby) Snapshot() Snapshot { return clone(l.state) }

// Facts are the changes made since the lobby was read, in order.
func (l *Lobby) Facts() []Fact { return slices.Clone(l.facts) }

func Open(
	id ID, organiser AccountID, country Country, region Region, teamSize, count uint32, rules Rules, now time.Time,
) (*Lobby, error) {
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
	l := &Lobby{state: Snapshot{
		ID: id, Version: 1, Organiser: organiser, Board: region.Board, Province: region.Province, Centre: region.Centre,
		TeamSize: teamSize, Phase: PhaseOpen, OpenedAt: now,
		Players: []Player{{Account: organiser, Country: country, Bet: Bet{Epicentre: region.Centre, Count: count}}},
	}}
	l.facts = append(l.facts, Opened{Lobby: l.Snapshot()})
	return l, nil
}

// Seats: the account plays in the lobby.
func (l *Lobby) Seats(account AccountID) bool { return l.seat(account) >= 0 }

func (l *Lobby) Join(account AccountID, country Country, rules Rules) error {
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
	l.state.Players = append(l.state.Players, Player{Account: account, Country: country})
	l.facts = append(l.facts, Joined{Lobby: l.state.ID, Version: l.state.Version, Account: account, Country: country})
	l.clearReady()
	return nil
}

// Leave takes the player out of an open lobby. The organiser leaving cancels it.
func (l *Lobby) Leave(account AccountID, now time.Time) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.touch()
	l.facts = append(l.facts, Left{Lobby: l.state.ID, Version: l.state.Version, Account: account, Reason: LeftByChoice})
	if account == l.state.Organiser {
		return l.Cancel(OrganiserLeft, now)
	}
	l.state.Players = slices.Delete(l.state.Players, at, at+1)
	return nil
}

// SetBet sets the player's bet; board is the one its epicentre is on.
func (l *Lobby) SetBet(account AccountID, bet Bet, board string, rules Rules) error {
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
		return fmt.Errorf("%w: tile %d is not on the lobby's board %s", ErrInvalidBet, bet.Epicentre, l.state.Board)
	}
	player := &l.state.Players[at]
	if player.Bet == bet && !player.Short {
		return nil
	}
	l.touch()
	player.Bet, player.Short = bet, false
	l.facts = append(l.facts, BetChanged{Lobby: l.state.ID, Version: l.state.Version, Account: account, Bet: bet})
	l.clearReady()
	return nil
}

func (l *Lobby) MarkReady(account AccountID) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	if l.state.Players[at].Ready {
		return nil
	}
	l.touch()
	l.state.Players[at].Ready = true
	l.facts = append(l.facts, ReadyMarked{Lobby: l.state.ID, Version: l.state.Version, Account: account})
	return nil
}

func (l *Lobby) Kick(by, account AccountID) error {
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
	l.facts = append(l.facts, Kicked{Lobby: l.state.ID, Version: l.state.Version, Account: account})
	return nil
}

// Lock closes the lobby to joins and leaves; the reconciler then locks each bet's tiles.
func (l *Lobby) Lock(by AccountID) error {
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
	l.facts = append(l.facts, LockingStarted{Lobby: l.state.ID, Version: l.state.Version})
	return nil
}

// Unheld are the bets of the round with no lock confirmed yet, each with its lock if one was kept.
func (l *Lobby) Unheld() []Player {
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
func (l *Lobby) LockOf(account AccountID) (BetLock, bool) {
	held, ok := l.lockOf(account)
	if !ok {
		return BetLock{}, false
	}
	held.Tiles = slices.Clone(held.Tiles)
	return *held, true
}

// Hold keeps the lock planet is about to be asked for.
func (l *Lobby) Hold(account AccountID, lock LockID, tiles []TileID) error {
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
	return nil
}

// Confirm marks a lock planet made. Once every bet is locked, the battle starts after the rules' delay.
func (l *Lobby) Confirm(lock LockID, now time.Time, rules Rules) error {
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
func (l *Lobby) Seal(now time.Time, rules Rules) bool {
	if l.state.Phase != PhaseLocking || len(l.Unheld()) > 0 {
		return false
	}
	startsAt := now.Add(rules.startDelay)
	l.touch()
	l.state.Phase = PhaseLocked
	l.state.LockedAt, l.state.StartsAt = &now, &startsAt
	l.facts = append(l.facts, LockingDone{Lobby: l.state.ID, Version: l.state.Version, StartsAt: startsAt})
	return true
}

// FallShort stops the locking: the player held fewer tiles than its bet. Its locks given back, the lobby opens again.
func (l *Lobby) FallShort(account AccountID, held uint32) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	l.touch()
	l.state.Phase = PhaseReopening
	l.state.Players[at].Short = true
	l.facts = append(l.facts, BetShort{
		Lobby: l.state.ID, Version: l.state.Version, Account: account, Count: l.state.Players[at].Bet.Count, Held: held,
	})
	return nil
}

// Repick gives up the player's lock planet refused, its tiles changed hands since the pick, for the tiles held now.
func (l *Lobby) Repick(account AccountID, lock LockID, tiles []TileID) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	if held, ok := l.lockOf(account); ok && !held.Locked {
		held.Freed = true
	}
	return l.Hold(account, lock, tiles)
}

// Stop ends the locking: its locks given back, the lobby opens again.
func (l *Lobby) Stop(reason StopReason) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	l.touch()
	l.stop(reason)
	return nil
}

// Unseat takes out, before the bets are locked, every player whose flag is no longer its seat's: a player plays for
// its flag. flags holds every player's flag now.
func (l *Lobby) Unseat(flags map[AccountID]Country, now time.Time) error {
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
			Lobby: l.state.ID, Version: l.state.Version, Account: account, Reason: AllegianceChanged,
		})
	}
	if slices.Contains(gone, l.state.Organiser) {
		return l.Cancel(OrganiserLeft, now)
	}
	l.state.Players = slices.DeleteFunc(l.state.Players, func(p Player) bool { return slices.Contains(gone, p.Account) })
	l.stop(StoppedAllegiance)
	return nil
}

func (l *Lobby) stop(reason StopReason) {
	l.state.Phase = PhaseReopening
	l.facts = append(l.facts, LockingStopped{Lobby: l.state.ID, Version: l.state.Version, Reason: reason})
	l.clearReady()
}

// Holding are the locks planet may hold: every lock kept and not given back.
func (l *Lobby) Holding() []BetLock {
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
func (l *Lobby) Free(lock LockID) {
	for i := range l.state.Locks {
		if l.state.Locks[i].Lock == lock {
			l.state.Locks[i].Freed = true
		}
	}
}

// Release ends a reopening or a cancelling once every lock is given back.
func (l *Lobby) Release(now time.Time) bool {
	if len(l.Holding()) > 0 {
		return false
	}
	switch l.state.Phase {
	case PhaseReopening:
		l.touch()
		l.state.Phase = PhaseOpen
		l.facts = append(l.facts, Reopened{Lobby: l.state.ID, Version: l.state.Version})
		l.clearReady()
		return true
	case PhaseCancelling:
		l.cancelled(now)
		return true
	case PhaseOpen, PhaseLocking, PhaseLocked, PhasePlaying, PhaseSettling, PhaseFinished, PhaseCancelled:
	}
	return false
}

func (l *Lobby) cancelled(now time.Time) {
	l.touch()
	l.state.Phase = PhaseCancelled
	l.state.EndedAt = &now
	l.facts = append(l.facts, BattleCancelled{Lobby: l.state.ID, Version: l.state.Version, Reason: l.state.Cancel})
}

// Due: the lobby is locked and its battle's time came.
func (l *Lobby) Due(now time.Time) bool {
	return l.state.Phase == PhaseLocked && l.state.StartsAt != nil && !now.Before(*l.state.StartsAt)
}

func (l *Lobby) Start() error {
	if l.state.Phase != PhaseLocked {
		return ErrWrongPhase
	}
	l.touch()
	l.state.Phase = PhasePlaying
	l.facts = append(l.facts, MatchStarted{Lobby: l.state.ID, Version: l.state.Version})
	return nil
}

// Teams are the lobby's countries in the order they came, each with its players.
func (l *Lobby) Teams() []Team {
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
func (l *Lobby) Stakes() []TileID {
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
func (l *Lobby) Plan(ranking []Country, positions Positions) error {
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
	l.facts = append(l.facts, Settling{Lobby: l.state.ID, Version: l.state.Version, Ranking: slices.Clone(ranking)})
	return nil
}

// Transfer is what planet moves: the winners' awards, under every lock of the round.
func (l *Lobby) Transfer() ([]LockID, []Award, Country) {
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
func (l *Lobby) Finish(now time.Time) error {
	if l.state.Phase != PhaseSettling {
		return ErrWrongPhase
	}
	l.touch()
	for i := range l.state.Locks {
		l.state.Locks[i].Freed = true
	}
	l.state.Phase = PhaseFinished
	l.state.EndedAt = &now
	l.facts = append(l.facts, BattleFinished{
		Lobby: l.state.ID, Version: l.state.Version, Ranking: slices.Clone(l.state.Ranking),
		Outcomes: l.Outcomes(), Gifts: slices.Clone(l.state.Gifts),
	})
	return nil
}

// Cancel gives every lock back and moves nothing. A cancel told twice changes nothing.
func (l *Lobby) Cancel(reason CancelReason, now time.Time) error {
	switch l.state.Phase {
	case PhaseCancelled, PhaseCancelling:
		return nil
	case PhaseFinished:
		return ErrOver
	case PhaseSettling:
		if reason != PlanetRefused {
			return ErrSettling
		}
	case PhaseOpen, PhaseLocking, PhaseReopening, PhaseLocked, PhasePlaying:
	}
	l.state.Cancel = reason
	if len(l.Holding()) == 0 {
		l.cancelled(now)
		return nil
	}
	l.touch()
	l.state.Phase = PhaseCancelling
	l.facts = append(l.facts, Cancelling{Lobby: l.state.ID, Version: l.state.Version, Reason: reason})
	return nil
}

// Outcomes are the tiles each player won and lost.
func (l *Lobby) Outcomes() []Outcome {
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

func (l *Lobby) touch() { l.state.Version++ }

func (l *Lobby) clearReady() {
	cleared := false
	for i := range l.state.Players {
		if l.state.Players[i].Ready {
			l.state.Players[i].Ready, cleared = false, true
		}
	}
	if cleared {
		l.facts = append(l.facts, ReadyCleared{Lobby: l.state.ID, Version: l.state.Version})
	}
}

func (l *Lobby) seat(account AccountID) int {
	return slices.IndexFunc(l.state.Players, func(p Player) bool { return p.Account == account })
}

func (l *Lobby) seats(country Country) uint32 {
	seats := uint32(0)
	for _, player := range l.state.Players {
		if player.Country == country {
			seats++
		}
	}
	return seats
}

func (l *Lobby) countries() []Country {
	var countries []Country
	for _, player := range l.state.Players {
		if !slices.Contains(countries, player.Country) {
			countries = append(countries, player.Country)
		}
	}
	return countries
}

func (l *Lobby) countryOf(account AccountID) Country {
	if at := l.seat(account); at >= 0 {
		return l.state.Players[at].Country
	}
	return ""
}

func (l *Lobby) lockOf(account AccountID) (*BetLock, bool) {
	for i := range l.state.Locks {
		held := &l.state.Locks[i]
		if held.Account == account && held.Round == l.state.Round && !held.Freed {
			return &l.state.Locks[i], true
		}
	}
	return nil, false
}

func (l *Lobby) roundLocks() []BetLock {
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

func clone(s Snapshot) Snapshot {
	s.Players = slices.Clone(s.Players)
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
