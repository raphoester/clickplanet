package announcements

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/mutes"
)

type AnnouncementID uuid.UUID

var ErrInvalidID = errors.New("an announcement's id is a UUID")

func AnnouncementIDOf(id string) (AnnouncementID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return AnnouncementID{}, fmt.Errorf("%w: %q", ErrInvalidID, id)
	}
	return AnnouncementID(parsed), nil
}

type Kind string

const (
	KindBomb        Kind = "bomb"
	KindMute        Kind = "mute"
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
	KindMove Kind = "move"
	// A player opened a clash (clashes' ClashOpened).
	KindClashOpened Kind = "clash_opened"
	// A clash ended and its tiles moved (clashes' ClashEnded).
	KindClashEnded Kind = "clash_ended"
)

var (
	ErrUnknownKind = errors.New("an announcement of a kind nobody knows")
	ErrNoTime      = errors.New("an announcement has no time")
)

func Kinds() []Kind {
	return []Kind{
		KindBomb, KindMute, KindRound, KindFortify, KindChampion, KindFlagMission, KindKnockOut, KindRally, KindBoardSwitched,
		KindTsunami, KindMove, KindClashOpened, KindClashEnded,
	}
}

func (k Kind) Known() bool { return slices.Contains(Kinds(), k) }

// An announcement is told in a room, as a message is: the world, or a flag's room. The world shows every one.
type Announcement struct {
	id      AnnouncementID
	kind    Kind
	at      time.Time
	room    messages.Room
	payload json.RawMessage
}

func NewAnnouncement(id AnnouncementID, kind Kind, at time.Time, payload json.RawMessage) Announcement {
	return Announcement{id: id, kind: kind, at: at, room: messages.World, payload: payload}
}

// The same line told in room: the world shows it still.
func (a Announcement) WithRoom(room messages.Room) Announcement {
	a.room = room
	return a
}

func (a Announcement) ID() AnnouncementID { return a.id }

func (a Announcement) Kind() Kind { return a.kind }

func (a Announcement) At() time.Time { return a.at }

func (a Announcement) Room() messages.Room { return a.room }

func (a Announcement) In(room messages.Room) bool { return room == messages.World || room == a.room }

func (a Announcement) Payload() json.RawMessage { return a.payload }

var ErrInvalidPayload = errors.New("an announcement's payload is a JSON object")

// PayloadOf is the values a page writes a line with, as another module sent them.
func PayloadOf(text string) (json.RawMessage, error) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &values); err != nil || values == nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidPayload, text)
	}
	return json.RawMessage(text), nil
}

// Named after the fact it tells, so a fact told twice is announced once.
func toldOnce(fact string) AnnouncementID {
	return AnnouncementID(uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://clickplanet.lol/"+fact)))
}

type Muted struct {
	mute     mutes.MuteID
	name     string
	kind     mutes.Kind
	duration time.Duration
}

func MutedOf(mute mutes.MuteID, name string, kind mutes.Kind, duration time.Duration) Muted {
	return Muted{mute: mute, name: name, kind: kind, duration: duration}
}

// A line kept before kinds has no kind: it was a mute of the whole chat.
type mutedPayload struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Seconds int64  `json:"seconds"`
}

func (m Muted) Announcement(at time.Time) (Announcement, error) {
	payload, err := json.Marshal(mutedPayload{Name: m.name, Kind: m.kind.String(), Seconds: int64(m.duration / time.Second)})
	if err != nil {
		return Announcement{}, fmt.Errorf("failed to encode a mute announcement: %w", err)
	}
	return NewAnnouncement(toldOnce("mutes/"+m.mute.String()), KindMute, at, payload), nil
}

type Storage interface {
	AppendOnce(ctx context.Context, announcement Announcement) (bool, error)
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}
