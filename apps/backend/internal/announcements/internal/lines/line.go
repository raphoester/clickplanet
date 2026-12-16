package lines

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpboards"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpsession"
)

type LineID uuid.UUID

func (l LineID) String() string { return uuid.UUID(l).String() }

type AccountID = cpsession.AccountID

var NoAccount = cpsession.NoAccount

func AccountIDOf(value string) AccountID {
	id, err := uuid.Parse(value)
	if err != nil {
		return cpsession.NoAccount
	}
	return AccountID(id)
}

// The kinds of line the chat shows that the game tells: the chat's own, a mute, is not one.
type Kind string

const (
	KindBomb        Kind = "bomb"
	KindRound       Kind = "round"
	KindFortify     Kind = "fortify"
	KindChampion    Kind = "champion"
	KindFlagMission Kind = "flag_mission"
	KindKnockOut    Kind = "knock_out"
	KindRally       Kind = "rally"
	// The world's map moved onto a larger board (planet's BoardSwitched).
	KindBoardSwitched Kind = "board_switched"
	KindTsunami       Kind = "tsunami"
	// A player moved every tile it held to the flag it paid for (planet's TilesMoved).
	KindMove        Kind = "move"
	KindClashOpened Kind = "clash_opened"
	KindClashEnded  Kind = "clash_ended"
	// A fact of one clash, told in its room alone.
	KindClashFact Kind = "clash_fact"
)

// A line is told in the world, and in a flag's room too when it names one: the world shows those. A line told in a
// clash's room is told there alone.
type Line struct {
	id        LineID
	kind      Kind
	at        time.Time
	flagRoom  string
	clashRoom string
	payload   json.RawMessage
}

func NewLine(id LineID, kind Kind, at time.Time, payload json.RawMessage) Line {
	return Line{id: id, kind: kind, at: at, payload: payload}
}

// The same line told in the flag's room: the world shows it still.
func (l Line) InFlagRoom(flag string) Line {
	l.flagRoom = flag
	return l
}

// The line told in the clash's room alone.
func (l Line) InClashRoom(clash string) Line {
	l.clashRoom = clash
	return l
}

func (l Line) ID() LineID { return l.id }

func (l Line) Kind() Kind { return l.kind }

func (l Line) At() time.Time { return l.at }

// FlagRoom is the flag whose room tells the line too: none for the world alone.
func (l Line) FlagRoom() string { return l.flagRoom }

// ClashRoom is the clash whose room alone tells the line: none for a line the world shows.
func (l Line) ClashRoom() string { return l.clashRoom }

func (l Line) Payload() json.RawMessage { return l.payload }

// Named after the fact it tells, so a fact told twice is announced once.
func toldOnce(fact string) LineID {
	return LineID(uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://clickplanet.lol/"+fact)))
}

type Bomb struct {
	position uint64
	name     string
	country  string
	ground   string
	landmass uint32
	tile     uint32
	cleared  uint32
	// A wave's: the grounds its water reached, most tiles first.
	grounds []string
	fish    uint64
}

func BombOf(
	position uint64, name string, country string, ground string, landmass uint32, tile uint32, cleared uint32,
	grounds []string, fish uint64,
) Bomb {
	return Bomb{
		position: position, name: name, country: country, ground: ground, landmass: landmass, tile: tile,
		cleared: cleared, grounds: grounds, fish: fish,
	}
}

type bombPayload struct {
	Name     string `json:"name,omitempty"`
	Country  string `json:"country"`
	Ground   string `json:"ground,omitempty"`
	Landmass uint32 `json:"landmass,omitempty"`
	Tile     uint32 `json:"tile,omitempty"`
	Cleared  uint32 `json:"cleared"`
	Fish     uint64 `json:"fish,omitempty"`
}

func (b Bomb) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(bombPayload{
		Name: b.name, Country: b.country, Ground: b.ground, Landmass: b.landmass, Tile: b.tile, Cleared: b.cleared,
		Fish: b.fish,
	})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a bomb announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/bomb", b.position)), KindBomb, at, payload), nil
}

// A read orders the lines by time: the wave's line comes this long after the blast's, which keeps it second.
const waveAfterBlast = time.Millisecond

func (b Bomb) Lines(at time.Time) ([]Line, error) {
	blast, err := b.Line(at)
	if err != nil {
		return nil, err
	}
	if len(b.grounds) == 0 {
		return []Line{blast}, nil
	}
	wave, err := TsunamiOf(b.position, b.country, b.grounds).Line(at.Add(waveAfterBlast))
	if err != nil {
		return nil, err
	}
	return []Line{blast, wave}, nil
}

// Tsunami is the wave a bomb at sea raised, and the grounds its water reached, most tiles first.
type Tsunami struct {
	position uint64
	country  string
	grounds  []string
}

func TsunamiOf(position uint64, country string, grounds []string) Tsunami {
	return Tsunami{position: position, country: country, grounds: grounds}
}

type tsunamiPayload struct {
	Country string   `json:"country"`
	Grounds []string `json:"grounds"`
}

func (t Tsunami) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(tsunamiPayload{Country: t.country, Grounds: t.grounds})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a tsunami announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/tsunami", t.position)), KindTsunami, at, payload), nil
}

// Below this many of earth-1's tiles a fortify is a small island somewhere, and the chat says nothing of it: on another
// board, as much ground.
const fortifyNewsTiles = 50

// A fortify names its province and the landmass it is inside; one made before fortify played on provinces (2026-11-18)
// names its landmass alone.
type Fortify struct {
	position uint64
	country  string
	ground   string
	province uint32
	landmass uint32
	tiles    uint32
	scale    cpboards.Scale
}

// FortifyOf is a fortify of tiles of a board of that scale.
func FortifyOf(
	position uint64, country string, ground string, province uint32, landmass uint32, tiles uint32, scale cpboards.Scale,
) Fortify {
	return Fortify{
		position: position, country: country, ground: ground, province: province, landmass: landmass, tiles: tiles,
		scale: scale,
	}
}

func (f Fortify) Newsworthy() bool { return int(f.tiles) >= f.scale.Tiles(fortifyNewsTiles) }

type fortifyPayload struct {
	Country  string `json:"country"`
	Ground   string `json:"ground"`
	Province uint32 `json:"province,omitempty"`
	Landmass uint32 `json:"landmass"`
	Tiles    uint32 `json:"tiles"`
}

func (f Fortify) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(fortifyPayload{
		Country: f.country, Ground: f.ground, Province: f.province, Landmass: f.landmass, Tiles: f.tiles,
	})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a fortify announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/fortify", f.position)), KindFortify, at, payload), nil
}

// KnockOut is a flag an arena knocked out, and the flag whose take felled its capital.
type KnockOut struct {
	position uint64
	country  string
	by       string
}

func KnockOutOf(position uint64, country string, by string) KnockOut {
	return KnockOut{position: position, country: country, by: by}
}

type knockOutPayload struct {
	Country string `json:"country"`
	By      string `json:"by"`
}

func (k KnockOut) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(knockOutPayload{Country: k.country, By: k.by})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a knock-out announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/knock-out", k.position)), KindKnockOut, at, payload), nil
}

// Switch is the world's map moved onto another board, its land carried over: the page tells how much more ground.
type Switch struct {
	position           uint64
	from, to           string
	fromTiles, toTiles uint32
}

func SwitchOf(position uint64, from string, to string, fromTiles uint32, toTiles uint32) Switch {
	return Switch{position: position, from: from, to: to, fromTiles: fromTiles, toTiles: toTiles}
}

type switchPayload struct {
	From      string `json:"from"`
	To        string `json:"to"`
	FromTiles uint32 `json:"fromTiles"`
	ToTiles   uint32 `json:"toTiles"`
}

func (s Switch) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(switchPayload{From: s.from, To: s.to, FromTiles: s.fromTiles, ToTiles: s.toTiles})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a switch announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/board-switched", s.position)), KindBoardSwitched, at, payload), nil
}

type RallyID string

var ErrNoRally = errors.New("no rally id")

func RallyIDOf(id string) (RallyID, error) {
	if id == "" {
		return "", ErrNoRally
	}
	return RallyID(id), nil
}

// Rally is a player who called a rally for its flag on a landmass: told in the flag's room.
type Rally struct {
	id       RallyID
	name     string
	country  string
	ground   string
	landmass uint32
}

func RallyOf(id RallyID, name string, country string, ground string, landmass uint32) Rally {
	return Rally{id: id, name: name, country: country, ground: ground, landmass: landmass}
}

type rallyPayload struct {
	Name     string `json:"name"`
	Country  string `json:"country"`
	Ground   string `json:"ground,omitempty"`
	Landmass uint32 `json:"landmass,omitempty"`
}

func (r Rally) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(rallyPayload{Name: r.name, Country: r.country, Ground: r.ground, Landmass: r.landmass})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a rally announcement: %w", err)
	}
	return NewLine(toldOnce("rallies/"+string(r.id)), KindRally, at, payload).
		InFlagRoom(r.country), nil
}

// Move is a player who moved every tile it held to the flag it paid for: told in the world.
type Move struct {
	position uint64
	name     string
	country  string
	tiles    uint32
}

func MoveOf(position uint64, name string, country string, tiles uint32) Move {
	return Move{position: position, name: name, country: country, tiles: tiles}
}

type movePayload struct {
	Name    string `json:"name"`
	Country string `json:"country"`
	Tiles   uint32 `json:"tiles"`
}

func (m Move) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(movePayload{Name: m.name, Country: m.country, Tiles: m.tiles})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a move announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("ledger/%d/move", m.position)), KindMove, at, payload), nil
}

type ClashOpened struct {
	id       string
	name     string
	country  string
	board    string
	province uint32
	count    uint32
}

func ClashOpenedOf(id string, name string, country string, board string, province uint32, count uint32) ClashOpened {
	return ClashOpened{id: id, name: name, country: country, board: board, province: province, count: count}
}

type clashOpenedPayload struct {
	Clash    string `json:"clash"`
	Name     string `json:"name"`
	Country  string `json:"country"`
	Board    string `json:"board"`
	Province uint32 `json:"province"`
	Count    uint32 `json:"count"`
}

func (l ClashOpened) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(clashOpenedPayload{
		Clash: l.id, Name: l.name, Country: l.country, Board: l.board, Province: l.province, Count: l.count,
	})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a clash announcement: %w", err)
	}
	return NewLine(toldOnce("clashes/"+l.id+"/opened"), KindClashOpened, at, payload), nil
}

type ClashEnded struct {
	id       string
	winner   string
	board    string
	province uint32
	tiles    uint32
}

func ClashEndedOf(id string, winner string, board string, province uint32, tiles uint32) ClashEnded {
	return ClashEnded{id: id, winner: winner, board: board, province: province, tiles: tiles}
}

type clashEndedPayload struct {
	Winner   string `json:"winner"`
	Board    string `json:"board"`
	Province uint32 `json:"province"`
	Tiles    uint32 `json:"tiles"`
}

func (b ClashEnded) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(clashEndedPayload{Winner: b.winner, Board: b.board, Province: b.province, Tiles: b.tiles})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a clash announcement: %w", err)
	}
	return NewLine(toldOnce("clashes/"+b.id+"/ended"), KindClashEnded, at, payload), nil
}

const podium = 3

type Place struct {
	country string
	rank    uint32
	points  uint32
}

func PlaceOf(country string, rank uint32, points uint32) Place {
	return Place{country: country, rank: rank, points: points}
}

type Round struct {
	season uint32
	number uint32
	finale bool
	// own is a battle's round: numbered apart from the days, and worth times a day's points.
	own    bool
	times  uint32
	podium []Place
}

func DayOf(season uint32, number uint32) Round {
	return Round{season: season, number: number}
}

func BattleOf(season uint32, number uint32, finale bool, times uint32) Round {
	return Round{season: season, number: number, finale: finale, own: true, times: times}
}

func (r Round) Placed(places []Place) Round {
	kept := make([]Place, 0, podium)
	for _, place := range places {
		if place.rank <= podium && place.points > 0 {
			kept = append(kept, place)
		}
	}
	r.podium = kept
	return r
}

type placePayload struct {
	Country string `json:"country"`
	Rank    uint32 `json:"rank"`
	Points  uint32 `json:"points"`
}

type roundPayload struct {
	Number uint32         `json:"number"`
	Finale bool           `json:"finale,omitempty"`
	Own    bool           `json:"own,omitempty"`
	Times  uint32         `json:"times,omitempty"`
	Podium []placePayload `json:"podium"`
}

func (r Round) Line(at time.Time) (Line, error) {
	places := make([]placePayload, 0, len(r.podium))
	for _, place := range r.podium {
		places = append(places, placePayload{Country: place.country, Rank: place.rank, Points: place.points})
	}
	payload, err := json.Marshal(roundPayload{Number: r.number, Finale: r.finale, Own: r.own, Times: r.times, Podium: places})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a round announcement: %w", err)
	}
	kind := "rounds"
	if r.own {
		kind = "own-rounds"
	}
	return NewLine(toldOnce(fmt.Sprintf("seasons/%d/%s/%d", r.season, kind, r.number)), KindRound, at, payload), nil
}

type Champion struct {
	season    uint32
	countries []string
}

func ChampionOf(season uint32, table []Place) Champion {
	var countries []string
	for _, place := range table {
		if place.rank == 1 && place.points > 0 {
			countries = append(countries, place.country)
		}
	}
	return Champion{season: season, countries: countries}
}

func (c Champion) Crowned() bool { return len(c.countries) > 0 }

type championPayload struct {
	Season    uint32   `json:"season"`
	Countries []string `json:"countries"`
}

func (c Champion) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(championPayload{Season: c.season, Countries: c.countries})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a champion announcement: %w", err)
	}
	return NewLine(toldOnce(fmt.Sprintf("seasons/%d/champion", c.season)), KindChampion, at, payload), nil
}

type FlagMissionID string

var ErrNoFlagMission = errors.New("no flag mission id")

func FlagMissionIDOf(id string) (FlagMissionID, error) {
	if id == "" {
		return "", ErrNoFlagMission
	}
	return FlagMissionID(id), nil
}

// A flag finished its mission of the day: told in the world and in the flag's room.
type FlagMission struct {
	id      FlagMissionID
	country string
	points  uint32
	// A kind the chat does not know has none, and its line says the mission was done.
	mission string
	ground  string
	rival   string
	goal    uint32
}

func FlagMissionOf(id FlagMissionID, country string, points uint32) FlagMission {
	return FlagMission{id: id, country: country, points: points}
}

func (f FlagMission) TakingIn(ground string, goal uint32) FlagMission {
	f.mission, f.ground, f.rival, f.goal = "take_in", ground, "", goal
	return f
}

func (f FlagMission) BreakingShieldsOf(rival string, goal uint32) FlagMission {
	f.mission, f.ground, f.rival, f.goal = "break_shields", "", rival, goal
	return f
}

type flagMissionPayload struct {
	Country string `json:"country"`
	Points  uint32 `json:"points"`
	Mission string `json:"mission,omitempty"`
	Ground  string `json:"ground,omitempty"`
	Rival   string `json:"rival,omitempty"`
	Goal    uint32 `json:"goal,omitempty"`
}

func (f FlagMission) Line(at time.Time) (Line, error) {
	payload, err := json.Marshal(flagMissionPayload{
		Country: f.country, Points: f.points, Mission: f.mission, Ground: f.ground, Rival: f.rival, Goal: f.goal,
	})
	if err != nil {
		return Line{}, fmt.Errorf("failed to encode a flag mission announcement: %w", err)
	}
	return NewLine(toldOnce("flag-missions/"+string(f.id)), KindFlagMission, at, payload).
		InFlagRoom(f.country), nil
}

type RoundID string

type BookID string

var (
	ErrNoRound = errors.New("no round id")
	ErrNoBook  = errors.New("no book id")
)

func RoundIDOf(id string) (RoundID, error) {
	if id == "" {
		return "", ErrNoRound
	}
	return RoundID(id), nil
}

func (r RoundID) String() string { return string(r) }

func BookIDOf(id string) (BookID, error) {
	if id == "" {
		return "", ErrNoBook
	}
	return BookID(id), nil
}

func (b BookID) String() string { return string(b) }
