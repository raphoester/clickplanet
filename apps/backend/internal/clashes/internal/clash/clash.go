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
	ErrFixedBuyIn       = errors.New("the game, team size and bets are fixed for this clash")
	ErrOtherBoard       = fmt.Errorf("%w: its tile is not on the clash's board", ErrInvalidBet)
	ErrTeamSize         = errors.New("this team size cannot play")
	ErrSeatsTaken       = fmt.Errorf("%w: a country already seats more players", ErrTeamSize)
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
	Epicentre TileID
	Count     uint32
}

type OpeningBet struct {
	Count      uint32
	FixedBuyIn bool
}

type Player struct {
	Account    AccountID
	Country    Country
	Level      uint32
	Bet        Bet
	Stake      []TileID
	Ready      bool
	Short      bool
	ResultSeen bool
	Network    Network
}

// Kept before planet is asked, so a lock planet made and the module never heard of is still given back.
type BetLock struct {
	Lock    LockID
	Account AccountID
	Round   uint32
	Tiles   []TileID
	Locked  bool
	Freed   bool
}

type Award struct {
	Account AccountID
	Tiles   []TileID
}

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
	ID         ID
	Kind       Kind
	Version    uint64
	Organiser  AccountID
	OpeningBet uint32
	FixedBuyIn bool
	Board      string
	Province   uint32
	Centre     TileID
	TeamSize   uint32
	Game       Game
	Phase      Phase
	Round      uint32
	Players    []Player
	Kicked     []AccountID
	Locks      []BetLock
	StopMatch  bool
	OpenedAt   time.Time
	LockedAt   *time.Time
	StartsAt   *time.Time
	EndedAt    *time.Time
	Cancel     CancelReason
	Ranking    []Country
	Awards     []Award
	Gifts      []Gift
}

type Clash struct {
	state Snapshot
	facts []Fact
}

func ClashOf(snapshot Snapshot) *Clash {
	return &Clash{state: clone(snapshot)}
}

func (l *Clash) Snapshot() Snapshot { return clone(l.state) }

func (l *Clash) Facts() []Fact { return slices.Clone(l.facts) }

func Open(
	id ID, organiser AccountID, country Country, level uint32, region Region, game Game, teamSize uint32, opening OpeningBet,
	held []TileID, rules Rules, now time.Time,
) (*Clash, error) {
	if err := rules.checkRegion(region); err != nil {
		return nil, err
	}
	if err := rules.CheckGame(game); err != nil {
		return nil, err
	}
	if err := rules.checkTeamSize(teamSize); err != nil {
		return nil, err
	}
	count := opening.Count
	if err := rules.checkBet(count); err != nil {
		return nil, err
	}
	if country == "" {
		return nil, ErrNoFlag
	}
	tiles, short := stake(KindReal, held, count)
	if opening.FixedBuyIn && short {
		return nil, ErrShortBet
	}
	l := &Clash{state: Snapshot{
		ID: id, Kind: KindReal, Version: 1, Organiser: organiser, Board: region.Board, Province: region.Province, Centre: region.Centre,
		OpeningBet: count, FixedBuyIn: opening.FixedBuyIn, TeamSize: teamSize, Game: game, Phase: PhaseOpen, OpenedAt: now,
		Players: []Player{{
			Account: organiser, Country: country, Level: level, Bet: Bet{Epicentre: region.Centre, Count: count},
			Stake: tiles, Short: short, Ready: opening.FixedBuyIn,
		}},
	}}
	l.facts = append(l.facts, Opened{Clash: l.Snapshot()})
	return l, nil
}

func (l *Clash) Pot() uint32 {
	var pot uint32
	for _, player := range l.state.Players {
		pot += uint32(len(player.Stake)) //nolint:gosec // a few thousand tiles at most.
	}
	return pot
}

func (l *Clash) Seats(account AccountID) bool { return l.seat(account) >= 0 }

func (l *Clash) CheckBuyIn(shown *uint32) error {
	if l.state.FixedBuyIn != (shown != nil) || (shown != nil && *shown != l.state.OpeningBet) {
		return ErrFixedBuyIn
	}
	return nil
}

func (l *Clash) Join(account AccountID, country Country, level uint32, held []TileID, rules Rules) error {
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
	count := l.state.OpeningBet
	if l.state.FixedBuyIn {
		if err := rules.checkBet(count); err != nil {
			return err
		}
		if len(held) < int(count) {
			return ErrShortBet
		}
	} else {
		count = min(count, rules.mostBet, uint32(len(held))) //nolint:gosec // bounded by the board.
	}
	l.touch()
	l.state.Players = append(l.state.Players, Player{Account: account, Country: country, Level: level, Stake: []TileID{}})
	l.facts = append(l.facts, Joined{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Country: country, Level: level,
	})
	l.clearReady()
	if count > 0 || l.state.FixedBuyIn {
		player := &l.state.Players[len(l.state.Players)-1]
		l.setBet(player, Bet{Epicentre: l.state.Centre, Count: count}, held)
	}
	if l.state.FixedBuyIn {
		return l.MarkReady(account)
	}
	return nil
}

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

func (l *Clash) Epicentre(account AccountID, bet Bet) TileID {
	if account == l.state.Organiser {
		return l.state.Centre
	}
	return bet.Epicentre
}

func (l *Clash) SetBet(account AccountID, bet Bet, board string, held []TileID, rules Rules) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	if l.state.FixedBuyIn {
		return ErrFixedBuyIn
	}
	if err := rules.checkBet(bet.Count); err != nil {
		return err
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
	l.setBet(&l.state.Players[at], bet, held)
	return nil
}

func (l *Clash) setBet(player *Player, bet Bet, held []TileID) {
	tiles, short := stake(l.state.Kind, held, bet.Count)
	if player.Bet == bet && player.Short == short && slices.Equal(player.Stake, tiles) {
		return
	}
	l.touch()
	previous := player.Bet.Count
	player.Bet, player.Stake, player.Short = bet, tiles, short
	l.facts = append(l.facts, BetChanged{
		Clash: l.state.ID, Version: l.state.Version, Account: player.Account, Bet: bet, Previous: previous,
		Stake: slices.Clone(tiles), Short: short,
	})
	l.clearReady()
}

func (l *Clash) Restake(account AccountID, held []TileID) error {
	if l.state.Phase != PhaseOpen {
		return ErrNotOpen
	}
	at := l.seat(account)
	if at < 0 {
		return ErrNotSeated
	}
	player := &l.state.Players[at]
	if l.state.FixedBuyIn && player.Ready {
		return nil
	}
	tiles, short := stake(l.state.Kind, held, player.Bet.Count)
	if player.Short == short && slices.Equal(player.Stake, tiles) {
		return nil
	}
	l.touch()
	player.Stake, player.Short = tiles, short
	l.facts = append(l.facts, BetChanged{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Bet: player.Bet, Previous: player.Bet.Count,
		Stake: slices.Clone(tiles), Short: short,
	})
	return nil
}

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

func (l *Clash) Change(by AccountID, game Game, teamSize uint32, rules Rules) error {
	switch {
	case l.state.Phase != PhaseOpen:
		return ErrNotOpen
	case by != l.state.Organiser:
		return ErrNotOrganiser
	}
	if err := rules.CheckGame(game); err != nil {
		return err
	}
	if err := rules.checkTeamSize(teamSize); err != nil {
		return err
	}
	for _, country := range l.countries() {
		if seats := l.seats(country); seats > teamSize {
			return fmt.Errorf("%w: %s seats %d", ErrSeatsTaken, country, seats)
		}
	}
	if game == l.state.Game && teamSize == l.state.TeamSize {
		return nil
	}
	if l.state.FixedBuyIn {
		return ErrFixedBuyIn
	}
	l.touch()
	l.facts = append(l.facts, Changed{
		Clash: l.state.ID, Version: l.state.Version, Game: game, TeamSize: teamSize,
		WasGame: l.state.Game, WasTeamSize: l.state.TeamSize,
	})
	l.state.Game, l.state.TeamSize = game, teamSize
	l.clearReady()
	return nil
}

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

func (l *Clash) LockOf(account AccountID) (BetLock, bool) {
	held, ok := l.lockOf(account)
	if !ok {
		return BetLock{}, false
	}
	held.Tiles = slices.Clone(held.Tiles)
	return *held, true
}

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
	if !l.holds(tiles, l.state.Players[at].Bet.Count) {
		return fmt.Errorf("%w: %d tiles held for a bet of %d", ErrInvalidBet, len(tiles), l.state.Players[at].Bet.Count)
	}
	l.state.Locks = append(l.state.Locks, BetLock{
		Lock: lock, Account: account, Round: l.state.Round, Tiles: slices.Clone(tiles),
	})
	l.state.Players[at].Stake, l.state.Players[at].Short = slices.Clone(tiles), false
	return nil
}

func (l *Clash) holds(tiles []TileID, count uint32) bool {
	held := uint32(len(tiles)) //nolint:gosec // at most a bet.
	return held == count || (l.state.Kind == KindTest && held < count)
}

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
	tiles, short := stake(l.state.Kind, held, l.state.Players[at].Bet.Count)
	l.state.Players[at].Stake, l.state.Players[at].Short = tiles, short
	if l.state.FixedBuyIn {
		l.state.Players[at].Ready = false
	}
	l.facts = append(l.facts, BetShort{
		Clash: l.state.ID, Version: l.state.Version, Account: account, Count: l.state.Players[at].Bet.Count,
		Held: uint32(len(tiles)), Stake: slices.Clone(tiles), //nolint:gosec // fewer than a bet.
	})
	return nil
}

func (l *Clash) Repick(account AccountID, lock LockID, tiles []TileID) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	if held, ok := l.lockOf(account); ok && !held.Locked {
		held.Freed = true
	}
	return l.Hold(account, lock, tiles)
}

func (l *Clash) Stop(reason StopReason) error {
	if l.state.Phase != PhaseLocking {
		return ErrWrongPhase
	}
	l.touch()
	l.stop(reason)
	return nil
}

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

func (l *Clash) Free(lock LockID) {
	for i := range l.state.Locks {
		if l.state.Locks[i].Lock == lock {
			l.state.Locks[i].Freed = true
		}
	}
}

func (l *Clash) MatchStopped() {
	l.state.StopMatch = false
}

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
	if l.state.FixedBuyIn {
		return
	}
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

func stake(kind Kind, held []TileID, count uint32) ([]TileID, bool) {
	short := uint32(len(held)) < count //nolint:gosec // a few thousand tiles at most.
	if !short {
		held = held[:count]
	}
	return append([]TileID{}, held...), short && kind != KindTest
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
