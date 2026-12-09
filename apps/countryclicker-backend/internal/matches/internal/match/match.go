// Package match is one match: its room's countdown, its nations and seats, its small map in memory, the takes, the
// shields, the land cut off from its capital, the boxes and the charges they hold, the viruses, the bots, the nations
// knocked out or wiped out and the result.
// Nothing here locks: a room holds the match under its lock.
package match

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rules"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
)

var (
	ErrNotPlaying = errors.New("the match is not playing")
	ErrOffBoard   = errors.New("no such tile on the board")
	ErrHeld       = errors.New("the tile is already your nation's")
	ErrOutOfReach = errors.New("take a tile next to your land")
	ErrThrottled  = errors.New("no clicks left")
	ErrNotSeated  = errors.New("the caller has no seat in the match")
	ErrNoGround   = errors.New("the flag has no ground on the board")
	ErrStarted    = errors.New("the match has started: nobody joins it now")
	ErrFlagFull   = errors.New("the room has no seat left for the flag")
	ErrSeated     = errors.New("the guest has a seat in the match already")
	ErrNotEnded   = errors.New("the match has not ended")
	ErrOut        = errors.New("your nation is out: it holds no tile")
	ErrNoBomb     = errors.New("the seat holds no bomb")
	ErrNoVirus    = errors.New("the seat holds no virus")
	ErrFar        = errors.New("aim within reach of your land")
	ErrInfect     = errors.New("a virus takes only a tile of no flag or of an enemy, with no shield")
	ErrTogether   = errors.New("spread and enclose are one at a time")
	ErrBots       = errors.New("more bots than free seats")
	ErrFewNations = errors.New("a match needs two nations or more")
	ErrUnseated   = errors.New("the settings leave a seated guest without a seat")
	ErrBoard      = errors.New("the board is not the one of the room's map size")
)

type ID uuid.UUID

func (id ID) String() string {
	return uuid.UUID(id).String()
}

func ParseID(s string) (ID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ID{}, fmt.Errorf("not a match id: %w", err)
	}
	return ID(id), nil
}

// Player is a guest, as the match knows one: the guests module's id, by its string.
type Player struct {
	Guest string
	Name  string
}

type Phase int

const (
	Countdown Phase = iota + 1
	Playing
	Ended
)

// Owner is a tile's: 0 for neutral, else the nation's index plus one.
type Owner uint8

type Nation struct {
	Index   int
	Flag    ground.Flag
	Capital ground.Tile
}

func (n Nation) Owner() Owner {
	return Owner(n.Index + 1)
}

type Seat struct {
	Index  int
	Name   string
	Nation int
	// Empty for a bot.
	Guest   string
	bot     *bot
	payer   cpratelimit.Key
	takes   int
	charges Charges
}

func (s Seat) Bot() bool {
	return s.bot != nil
}

type Match struct {
	id ID
	// The room's: its first match's id. A rematch plays in the same room, under its own id.
	room   ID
	ground *ground.Ground
	rules  rules.Rules
	phase  Phase
	// The owner holds the countdown.
	stopped bool
	// How the bots play, from the rules' difficulty.
	botPlay botPlay
	// Each nation's target, the rival whose capital its bots go for: -1 for none. And the joints of the lands, read on
	// a bot's turn.
	aims   []int
	joints ground.Joints
	// How many box drops the match has played.
	drops  int
	reason EndReason

	countdownEnds time.Time
	endsAt        time.Time

	nations []Nation
	seats   []Seat

	owners []Owner
	// Each tile's seat whose take holds it, plus one: 0 for none.
	holders []uint8
	// Each tile's shields: a capital's from the start, and the ones its nation placed since.
	shields []uint8
	// Each nation's tiles, and whether it is out: a nation left with none is out for the rest of the match.
	tiles []int
	out   []bool
	// Each tile's box: its content is drawn when a take loots it.
	boxes []bool
	// The live viruses, and the one each infected tile spreads for.
	viruses   []*virus
	infection map[ground.Tile]*virus
	version   uint64
	// Every seat's clicks, on the match's own clock: none before it plays.
	clicks *cpratelimit.Limiter
	watch  *watch
	// The tiles the change being made took from a nation, for the cut that ends it; and the cut's walk.
	lost []loss
	walk ground.Walk
}

// EndReason is why a match ended.
type EndReason int

const (
	// Its time ran out: the nation with the most tiles wins.
	TimeUp EndReason = iota + 1
	// One nation stood alone, the others wiped out or knocked out.
	LastStanding
)

// New is a room for host, playing for flag: its countdown starts now.
func New(id ID, g *ground.Ground, r rules.Rules, host Player, flag ground.Flag, now time.Time) (*Match, error) {
	return open(id, id, g, r, host, flag, now)
}

// Next is the room's next match, once this one ended: the same room and rules, a fresh map, and the rematch's
// countdown from now. Host, who had a seat in this one, plays for the same flag.
func (m *Match) Next(id ID, host Player, now time.Time) (*Match, error) {
	if m.phase != Ended {
		return nil, ErrNotEnded
	}
	flag, ok := m.FlagOf(host.Guest)
	if !ok {
		return nil, ErrNotSeated
	}
	return open(id, m.room, m.ground, m.rules.Rematch(), host, flag, now)
}

func open(id, room ID, g *ground.Ground, r rules.Rules, host Player, flag ground.Flag, now time.Time) (*Match, error) {
	play, err := botPlayOf(r.Bots)
	if err != nil {
		return nil, err
	}
	if err := plays(r, g); err != nil {
		return nil, err
	}
	m := &Match{
		botPlay:       play,
		id:            id,
		room:          room,
		ground:        g,
		rules:         r,
		phase:         Countdown,
		countdownEnds: now.Add(r.Countdown),
		endsAt:        now.Add(r.Countdown + r.Length),
		owners:        make([]Owner, g.Tiles()),
		holders:       make([]uint8, g.Tiles()),
		shields:       make([]uint8, g.Tiles()),
		boxes:         make([]bool, g.Tiles()),
		infection:     map[ground.Tile]*virus{},
	}
	if err := m.Join(host, flag); err != nil {
		return nil, err
	}
	return m, nil
}

// plays is whether g is the board of the rules' map size.
func plays(r rules.Rules, g *ground.Ground) error {
	board, err := r.Size.Board()
	if err != nil {
		return err //nolint:wrapcheck // the rules name the size.
	}
	if board != g.Name() {
		return fmt.Errorf("%w: a %s map plays %s, not %s", ErrBoard, r.Size, board, g.Name())
	}
	return nil
}

// Join seats the player in the room, playing for flag: in the flag's nation when it has a free seat, else in a new
// nation when the room has room for one. The countdown goes on: a join never resets it.
func (m *Match) Join(player Player, flag ground.Flag) error {
	if m.phase != Countdown {
		return ErrStarted
	}
	if m.SeatOf(player.Guest) >= 0 {
		return ErrSeated
	}
	nation, err := m.nationFor(flag)
	if err != nil {
		return err
	}
	if nation == len(m.nations) {
		capital, _ := m.ground.Capital(flag)
		m.nations = append(m.nations, Nation{Index: nation, Flag: flag, Capital: capital})
	}
	m.seats = append(m.seats, Seat{
		Index: len(m.seats), Name: player.Name, Nation: nation, Guest: player.Guest,
	})
	return nil
}

// Fits is whether a newcomer playing for flag would get a seat.
func (m *Match) Fits(flag ground.Flag) bool {
	if m.phase != Countdown {
		return false
	}
	_, err := m.nationFor(flag)
	return err == nil
}

// nationFor is the nation a newcomer playing for flag sits in: the flag's own, or the next index for a new one. A new
// nation's capital is apart from every other's, and does not touch one: a guest chose its flag, so the rules'
// CapitalsApart, the draw's, never refuses it.
func (m *Match) nationFor(flag ground.Flag) (int, error) {
	capital, ok := m.ground.Capital(flag)
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrNoGround, flag)
	}
	for _, nation := range m.nations {
		if nation.Flag != flag {
			continue
		}
		if m.seated(nation.Index) >= m.rules.SeatsPerNation {
			return 0, fmt.Errorf("%w: %s", ErrFlagFull, flag)
		}
		return nation.Index, nil
	}
	if len(m.nations) >= m.rules.Nations() || m.crowds(flag, capital, rules.MinCapitalsApart) {
		return 0, fmt.Errorf("%w: %s", ErrFlagFull, flag)
	}
	return len(m.nations), nil
}

func (m *Match) seated(nation int) int {
	count := 0
	for _, seat := range m.seats {
		if seat.Nation == nation {
			count++
		}
	}
	return count
}

// Leave takes the guest's seat out of the room. A nation left with no seat goes too.
func (m *Match) Leave(guest string) error {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return ErrNotSeated
	}
	if m.phase != Countdown {
		return ErrStarted
	}
	m.leave(seat)
	return nil
}

// leave is only for a room still counting down: no tile is held yet, so seats and nations can be numbered again.
func (m *Match) leave(seat int) {
	nation := m.seats[seat].Nation
	m.seats = slices.Delete(m.seats, seat, seat+1)
	for i := range m.seats {
		m.seats[i].Index = i
	}
	if m.seated(nation) > 0 {
		return
	}
	m.nations = slices.Delete(m.nations, nation, nation+1)
	for i := range m.nations {
		m.nations[i].Index = i
	}
	for i := range m.seats {
		if m.seats[i].Nation > nation {
			m.seats[i].Nation--
		}
	}
}

// ChangeFlag moves the guest's seat to flag's nation, while the room counts down. A refused change leaves the seat
// where it was.
func (m *Match) ChangeFlag(guest string, flag ground.Flag) error {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return ErrNotSeated
	}
	if m.phase != Countdown {
		return ErrStarted
	}
	if m.nations[m.seats[seat].Nation].Flag == flag {
		return nil
	}
	nations, seats := slices.Clone(m.nations), slices.Clone(m.seats)
	player := Player{Guest: guest, Name: m.seats[seat].Name}
	m.leave(seat)
	if err := m.Join(player, flag); err != nil {
		m.nations, m.seats = nations, seats
		return err
	}
	return nil
}

// Rename gives the guest's seat its new name, while the room counts down: a seat that plays keeps the name it started
// with. It says whether the seat took it.
func (m *Match) Rename(guest, name string) bool {
	seat := m.SeatOf(guest)
	if seat < 0 || m.phase != Countdown || m.seats[seat].Name == name {
		return false
	}
	m.seats[seat].Name = name
	return true
}

// FlagOf is the flag the guest's seat plays for.
func (m *Match) FlagOf(guest string) (ground.Flag, bool) {
	seat := m.SeatOf(guest)
	if seat < 0 {
		return "", false
	}
	return m.nations[m.seats[seat].Nation].Flag, true
}

// Humans is how many seats guests hold.
func (m *Match) Humans() int {
	count := 0
	for _, seat := range m.seats {
		if !seat.Bot() {
			count++
		}
	}
	return count
}

// Take is a click that hit a tile: it changed hands, or a shield on it was struck and it kept its flag.
type Take struct {
	Tile ground.Tile
	// The tile's owner after the click: its own still, when a shield was struck.
	Owner   Owner
	Seat    int
	Version uint64
	// The seat's takes in the match, this one counted: a strike is none.
	Count int
	// Whether a shield took the click: the tile kept its flag.
	Struck bool
	// The clicks it spent.
	Cost float64
	// The tile's shields after the click: 0 on any change of owner.
	Shields int
	// What the click did to the nations: the ones it put out, and whether the match ended.
	Fall
}

// Fall is what a change did to the nations: the land it cut off from their capitals, blank at the change's version,
// the nations it knocked out, the ones it left with no tile, out for the rest of the match, and whether only one
// stands, which ends the match at once.
type Fall struct {
	Cut       []ground.Tile
	KnockOuts []KnockOut
	Out       []int
	Ended     bool
}

// KnockOut is a nation whose capital another took: its land goes blank, or to the taker's nation, held by the seat
// that took the capital, as the rules say.
type KnockOut struct {
	Nation  int
	By      int
	Seat    int
	Capital ground.Tile
	Version uint64
	// What became of the land: blank, or the taker's.
	Land rules.KnockOut
	// The tiles handed to the taker, or blanked.
	Taken, Cleared []ground.Tile
	// The taker's land the hand-over cut from its capital, blank too: none, as the land handed over links through the
	// capital taken.
	Cut []ground.Tile
}

// Change is one write to the match, in the order the match made it: a take, a claim of a charge, a blast, a box looted,
// the boxes dropped, a shield placed or a refill used.
type Change struct {
	Take      *Take
	Claim     *Claim
	Blast     *Blast
	Loot      *Loot
	Dropped   *Dropped
	Placement *Placement
	Refill    *Refilling
}

// Moment is what a tick did: the boxes dropped, the viruses' spreads, the bots' takes, charges and blasts, and whether
// the match started or ended.
type Moment struct {
	Started bool
	Changes []Change
	Out     []int
	Ended   bool
}

// Tick moves the match to now: the bots fill the room when the countdown is over, or at once when guests hold every
// seat; boxes drop, the viruses spread and the bots play while the match does, and the match ends when its time is up or
// one nation stands alone.
func (m *Match) Tick(now time.Time, random *rand.Rand) Moment {
	var moment Moment
	if m.watch != nil {
		m.watch.at = now
	}
	if m.phase == Countdown && !m.stopped && (!now.Before(m.countdownEnds) || m.Humans() == m.rules.Seats) {
		m.pickNations(random)
		m.start(now, random, m.dealt(m.rules.Seats-len(m.seats)))
		moment.Started = true
	}
	if m.phase == Playing && !now.Before(m.endsAt) {
		m.end(TimeUp)
		moment.Ended = true
		return moment
	}
	if m.phase == Playing {
		if dropped, ok := m.drop(now, random); ok {
			moment.Changes = append(moment.Changes, Change{Dropped: &dropped})
		}
		moment.Changes = append(moment.Changes, m.spreadViruses(now, random)...)
		moment.Changes = append(moment.Changes, m.playBots(now, random)...)
		for _, change := range moment.Changes {
			fall := change.fall()
			moment.Out = append(moment.Out, fall.Out...)
			moment.Ended = moment.Ended || fall.Ended
		}
	}
	return moment
}

func (c Change) fall() Fall {
	switch {
	case c.Take != nil:
		return c.Take.Fall
	case c.Claim != nil:
		return c.Claim.Fall
	case c.Blast != nil:
		return c.Blast.Fall
	}
	return Fall{}
}

func (m *Match) end(reason EndReason) {
	m.phase = Ended
	m.reason = reason
}

// Stop holds the countdown until the owner restarts it or starts the match.
func (m *Match) Stop() error {
	if m.phase != Countdown {
		return ErrStarted
	}
	m.stopped = true
	return nil
}

// Restart runs the countdown again, whole, from now.
func (m *Match) Restart(now time.Time) error {
	if m.phase != Countdown {
		return ErrStarted
	}
	m.stopped = false
	m.countdownEnds = now.Add(m.rules.Countdown)
	m.endsAt = m.countdownEnds.Add(m.rules.Length)
	return nil
}

// Stopped is whether the owner holds the countdown.
func (m *Match) Stopped() bool {
	return m.phase == Countdown && m.stopped
}

// StartNow starts the match with the guests seated and bots more, dealt to the nations with the fewest seats first.
func (m *Match) StartNow(bots int, now time.Time, random *rand.Rand) error {
	if m.phase != Countdown {
		return ErrStarted
	}
	if bots < 0 || bots > m.rules.Seats-len(m.seats) {
		return fmt.Errorf("%w: %d bots for %d free seats", ErrBots, bots, m.rules.Seats-len(m.seats))
	}
	seated := len(m.nations)
	m.pickNations(random)
	filled := m.dealt(bots)
	if len(filled) < 2 {
		m.nations = m.nations[:seated]
		return ErrFewNations
	}
	m.start(now, random, filled)
	return nil
}

// dealt is each nation's seats once bots more sit, one at a time in the nation with the fewest. The nations left with
// none come last, and play no part.
func (m *Match) dealt(bots int) []int {
	filled := make([]int, len(m.nations))
	for _, seat := range m.seats {
		filled[seat.Nation]++
	}
	for range bots {
		fewest := -1
		for nation, count := range filled {
			if count < m.rules.SeatsPerNation && (fewest < 0 || count < filled[fewest]) {
				fewest = nation
			}
		}
		if fewest < 0 {
			break
		}
		filled[fewest]++
	}
	for len(filled) > 0 && filled[len(filled)-1] == 0 {
		filled = filled[:len(filled)-1]
	}
	return filled
}

// Configure gives the room's next match the rules, on g, the board of their map size, while it counts down. Rules that
// would leave a seated guest without its seat are refused: on another board, each nation's flag needs a capital there,
// apart from the others' and not touching one.
func (m *Match) Configure(r rules.Rules, g *ground.Ground) error {
	if m.phase != Countdown {
		return ErrStarted
	}
	if err := r.Validate(); err != nil {
		return err //nolint:wrapcheck // the rules name why.
	}
	if err := plays(r, g); err != nil {
		return err
	}
	play, err := botPlayOf(r.Bots)
	if err != nil {
		return err
	}
	if len(m.nations) > r.Nations() {
		return fmt.Errorf("%w: %d nations seated, %d in the rules", ErrUnseated, len(m.nations), r.Nations())
	}
	for nation := range m.nations {
		if m.seated(nation) > r.SeatsPerNation {
			return fmt.Errorf("%w: %d seated in nation %d, %d a nation", ErrUnseated, m.seated(nation), nation,
				r.SeatsPerNation)
		}
	}
	if g != m.ground {
		if err := m.move(g); err != nil {
			return err
		}
	}
	m.rules, m.botPlay = r, play
	m.endsAt = m.countdownEnds.Add(r.Length)
	return nil
}

// move puts the room counting down on g: each nation on its flag's capital there. No tile is held yet.
func (m *Match) move(g *ground.Ground) error {
	moved := make([]Nation, len(m.nations))
	for i, nation := range m.nations {
		capital, ok := g.Capital(nation.Flag)
		if !ok {
			return fmt.Errorf("%w: %s has no ground on %s", ErrUnseated, nation.Flag, g.Name())
		}
		for _, other := range moved[:i] {
			if other.Capital == capital || slices.Contains(g.Touching(other.Capital), capital) {
				return fmt.Errorf("%w: %s's capital touches %s's on %s", ErrUnseated, nation.Flag, other.Flag, g.Name())
			}
		}
		nation.Capital = capital
		moved[i] = nation
	}
	m.ground, m.nations = g, moved
	m.owners = make([]Owner, g.Tiles())
	m.holders = make([]uint8, g.Tiles())
	m.shields = make([]uint8, g.Tiles())
	m.boxes = make([]bool, g.Tiles())
	return nil
}

// start fills each nation to its seats with bots: the nations with none go.
func (m *Match) start(now time.Time, random *rand.Rand, filled []int) {
	m.nations = m.nations[:len(filled)]
	for nation := range m.nations {
		for seated := m.seated(nation); seated < filled[nation]; seated++ {
			index := len(m.seats)
			m.seats = append(m.seats, Seat{
				Index:  index,
				Name:   fmt.Sprintf("Bot %d", index),
				Nation: nation,
				bot:    m.botPlay.bot(now, random),
			})
		}
	}
	m.tiles, m.out = make([]int, len(m.nations)), make([]bool, len(m.nations))
	for _, nation := range m.nations {
		m.owners[nation.Capital-1] = nation.Owner()
		m.shields[nation.Capital-1] = uint8(m.rules.CapitalShields) //nolint:gosec // the rules cap it at 255.
		m.tiles[nation.Index] = 1
	}
	m.phase = Playing
	m.endsAt = now.Add(m.rules.Length)
	m.boxes = make([]bool, m.ground.Tiles())
	m.bank(now, m.opening)
}

// pickNations gives the nations no human plays a real flag each: a capital the rules' CapitalsApart steps or more from
// every other's, near the humans' capitals. Each is the flag that leaves the humans' nations the fewest fronts, the most
// surrounded of them first. Among the flags that leave as few, the ones within the rules' near of a human nation's
// capital are drawn first, at random; when they run out, the nearest of the rest follow.
func (m *Match) pickNations(random *rand.Rand) {
	humans := slices.Clone(m.nations)
	flags := m.ground.Flags()
	random.Shuffle(len(flags), func(i, j int) { flags[i], flags[j] = flags[j], flags[i] })
	// Every flag within near ranks the same, so the shuffle draws among them.
	rank := make(map[ground.Flag]float64, len(flags))
	for _, flag := range flags {
		rank[flag] = max(m.awayFrom(humans, flag), float64(m.rules.NearKm))
	}
	slices.SortStableFunc(flags, func(a, b ground.Flag) int { return cmp.Compare(rank[a], rank[b]) })
	for len(m.nations) < m.rules.Nations() {
		nation, ok := m.spaced(flags, len(humans))
		if !ok {
			return
		}
		m.nations = append(m.nations, nation)
	}
}

func (m *Match) spaced(flags []ground.Flag, humans int) (Nation, bool) {
	for apart := m.rules.CapitalsApart; apart >= rules.MinCapitalsApart; apart-- {
		if nation, ok := m.fairest(flags, humans, apart); ok {
			return nation, true
		}
	}
	return Nation{}, false
}

// fairest is the nation to add for the first of the flags, apart steps from every capital, that leaves the room's first
// humans nations the fewest fronts.
func (m *Match) fairest(flags []ground.Flag, humans, apart int) (Nation, bool) {
	capitals := make([]ground.Tile, len(m.nations)+1)
	for i, nation := range m.nations {
		capitals[i] = nation.Capital
	}
	var best Nation
	var fewest []int
	for _, flag := range flags {
		capital, _ := m.ground.Capital(flag)
		if m.crowds(flag, capital, apart) {
			continue
		}
		capitals[len(m.nations)] = capital
		fronts := m.ground.Fronts(capitals)[:humans]
		slices.SortFunc(fronts, func(a, b int) int { return cmp.Compare(b, a) })
		if fewest == nil || slices.Compare(fronts, fewest) < 0 {
			best, fewest = Nation{Index: len(m.nations), Flag: flag, Capital: capital}, fronts
		}
	}
	return best, fewest != nil
}

// awayFrom is how far flag's capital is from the nearest of the nations' capitals, in km: 0 when there is none.
func (m *Match) awayFrom(nations []Nation, flag ground.Flag) float64 {
	if len(nations) == 0 {
		return 0
	}
	capital, _ := m.ground.Capital(flag)
	nearest := math.Inf(1)
	for _, nation := range nations {
		nearest = min(nearest, m.ground.Apart(nation.Capital, capital))
	}
	return nearest
}

// Near is whether flag's capital is within the rules' near of one of the room's nations'.
func (m *Match) Near(flag ground.Flag) bool {
	return m.awayFrom(m.nations, flag) <= float64(m.rules.NearKm)
}

func (m *Match) crowds(flag ground.Flag, capital ground.Tile, apart int) bool {
	for _, nation := range m.nations {
		if nation.Flag == flag || int(m.ground.StepsFrom(nation.Capital)[capital-1]) < apart {
			return true
		}
	}
	return false
}

// Click is a take of tile by the guest's seat, with spread or enclose when the guest switched one on and holds it: the
// take, then what the charge claimed, then the boxes looted.
func (m *Match) Click(guest string, tile ground.Tile, use Use, now time.Time, random *rand.Rand) ([]Change, error) {
	if use.Spread && use.Enclose {
		return nil, ErrTogether
	}
	seat := m.SeatOf(guest)
	if seat < 0 {
		return nil, ErrNotSeated
	}
	if m.phase != Playing || !now.Before(m.endsAt) {
		return nil, ErrNotPlaying
	}
	if m.out[m.seats[seat].Nation] {
		return nil, ErrOut
	}
	m.watch.at = now
	return m.click(seat, tile, use, random)
}

// Use is what a click spends: a spread click, or an enclosure. Neither is the plain click.
type Use struct {
	Spread  bool
	Enclose bool
}

func (m *Match) click(seat int, tile ground.Tile, use Use, random *rand.Rand) ([]Change, error) {
	if m.boxAtHome(seat, tile) {
		return []Change{m.open(seat, tile, random)}, nil
	}
	take, err := m.take(seat, tile)
	if err != nil {
		return nil, err
	}
	changes := []Change{{Take: &take}}
	changes = append(changes, m.looted(seat, []Take{take}, random)...)
	if m.phase != Playing {
		return changes, nil
	}
	var claim *Claim
	switch {
	case use.Spread && m.seats[seat].charges.Spreads > 0:
		claim = m.spread(seat, take)
	case use.Enclose && m.seats[seat].charges.Enclosures > 0 && !take.Struck:
		claim = m.enclose(seat, take.Tile)
	}
	if claim == nil {
		return changes, nil
	}
	changes = append(changes, Change{Claim: claim})
	return append(changes, m.looted(seat, claim.Takes, random)...), nil
}

// take is a click's take: on a tile next to the nation's land, not its own already.
func (m *Match) take(seat int, tile ground.Tile) (Take, error) {
	if !m.ground.Valid(tile) {
		return Take{}, ErrOffBoard
	}
	owner := m.nations[m.seats[seat].Nation].Owner()
	if m.owners[tile-1] == owner {
		return Take{}, ErrHeld
	}
	if !m.reaches(owner, tile) {
		return Take{}, ErrOutOfReach
	}
	cost := m.priceOf(seat, tile)
	if !m.pay(seat, cost) {
		return Take{}, ErrThrottled
	}
	m.version++
	take := m.hit(seat, tile)
	take.Cost = cost
	if !take.Struck {
		take.Fall = m.fall()
	}
	return take, nil
}

// hit is ClickPlanet's claim of one tile for the seat's nation, at the match's version: a click on an enemy tile with
// shields, a capital's or placed, strikes one and the tile keeps its flag; with none, or on neutral ground, the tile is
// taken, with no shield.
func (m *Match) hit(seat int, tile ground.Tile) Take {
	owner := m.nations[m.seats[seat].Nation].Owner()
	before := m.owners[tile-1]
	if before != 0 && m.shields[tile-1] > 0 {
		m.shields[tile-1]--
		return Take{
			Tile: tile, Owner: before, Seat: seat, Version: m.version, Count: m.seats[seat].takes, Struck: true,
			Shields: int(m.shields[tile-1]),
		}
	}
	m.set(tile, owner, seat+1)
	m.seats[seat].takes++
	return Take{Tile: tile, Owner: owner, Seat: seat, Version: m.version, Count: m.seats[seat].takes}
}

// set gives tile to owner, held by holder: every change of owner takes its shields off and cures it. A tile taken from
// a nation is noted for the cut.
func (m *Match) set(tile ground.Tile, owner Owner, holder int) {
	if infected := m.infection[tile]; infected != nil {
		infected.cure(tile)
		delete(m.infection, tile)
	}
	if before := m.owners[tile-1]; before != 0 {
		m.tiles[before-1]--
		if before != owner {
			m.lost = append(m.lost, loss{tile: tile, nation: int(before) - 1})
		}
	}
	if owner != 0 {
		m.tiles[owner-1]++
	}
	m.owners[tile-1] = owner
	m.holders[tile-1] = uint8(holder) //nolint:gosec // a match has a handful of seats.
	m.shields[tile-1] = 0
}

// fall ends a change: it blanks the land the change cut off, knocks out each nation whose capital another took, puts
// out every nation left with no tile, and ends the match when one nation stands alone, or none.
func (m *Match) fall() Fall {
	fall := Fall{Cut: m.cutOff()}
	for _, nation := range m.nations {
		if m.fallen(nation) {
			fall.KnockOuts = append(fall.KnockOuts, m.knockOut(nation))
		}
	}
	standing := 0
	for nation, tiles := range m.tiles {
		if tiles == 0 && !m.out[nation] {
			m.out[nation] = true
			fall.Out = append(fall.Out, nation)
		}
		if !m.out[nation] {
			standing++
		}
	}
	if standing <= 1 {
		m.end(LastStanding)
		fall.Ended = true
	}
	return fall
}

// A capital a bomb left blank falls to the next take of another nation.
func (m *Match) fallen(nation Nation) bool {
	holder := m.owners[nation.Capital-1]
	return !m.out[nation.Index] && holder != 0 && holder != nation.Owner()
}

// knockOut blanks the nation's land, or hands it to the taker of its capital, at a version of its own. The cut reads the
// taker's land after a hand-over.
func (m *Match) knockOut(nation Nation) KnockOut {
	by, seat := m.owners[nation.Capital-1], int(m.holders[nation.Capital-1])-1
	m.version++
	knockOut := KnockOut{
		Nation: nation.Index, By: int(by) - 1, Seat: seat, Capital: nation.Capital, Version: m.version,
		Land: m.rules.KnockOut,
	}
	var land []ground.Tile
	for i, owner := range m.owners {
		if owner == nation.Owner() {
			land = append(land, ground.Tile(i+1))
		}
	}
	if knockOut.Land == rules.ToTaker {
		for _, tile := range land {
			m.set(tile, by, seat+1)
		}
		knockOut.Taken = land
		knockOut.Cut = m.cutOff(knockOut.By)
		return knockOut
	}
	for _, tile := range land {
		m.set(tile, 0, 0)
	}
	knockOut.Cleared = land
	knockOut.Cut = m.cutOff()
	return knockOut
}

// Out is whether the nation holds no tile: out for the rest of the match.
func (m *Match) Out(nation int) bool {
	return m.phase != Countdown && m.out[nation]
}

func (m *Match) OutFor(guest string) bool {
	seat := m.SeatOf(guest)
	return seat >= 0 && m.Out(m.seats[seat].Nation)
}

// reaches is whether the nation's land touches tile, or a bridge from its land ends there.
func (m *Match) reaches(owner Owner, tile ground.Tile) bool {
	for _, other := range m.ground.Touching(tile) {
		if m.owners[other-1] == owner {
			return true
		}
	}
	return false
}

// SeatOf is the guest's seat: -1 for none.
func (m *Match) SeatOf(guest string) int {
	for _, seat := range m.seats {
		if seat.Guest != "" && seat.Guest == guest {
			return seat.Index
		}
	}
	return -1
}
