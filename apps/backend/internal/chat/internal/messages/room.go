package messages

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Where a message is said: the chat everyone reads, the room of one flag, or the room of one clash.
type Room string

const World Room = "world"

const clashPrefix = "clash:"

func FlagRoom(flag string) Room {
	return Room(flag)
}

// No flag id holds a colon, so a clash's room is never a flag's.
func ClashRoom(clash uuid.UUID) Room {
	return Room(clashPrefix + clash.String())
}

var (
	ErrTwoRooms    = errors.New("a call names one room: a flag's or a clash's")
	ErrNoClashRoom = errors.New("a clash's room is named by the clash's UUID")
	ErrNotInRoom   = errors.New("the caller does not play for the flag of the room")
	ErrNotWriter   = errors.New("the caller is not one of the room's writers")
	ErrRoomClosed  = errors.New("the room is closed: it is read, not written")
)

// No flag and no clash on the wire is the chat everyone reads.
func RoomOf(flagRoom string, clashRoom string) (Room, error) {
	switch {
	case flagRoom != "" && clashRoom != "":
		return "", ErrTwoRooms
	case clashRoom != "":
		clash, err := uuid.Parse(clashRoom)
		if err != nil {
			return "", fmt.Errorf("%w: %q", ErrNoClashRoom, clashRoom)
		}
		return ClashRoom(clash), nil
	case flagRoom != "":
		return FlagRoom(flagRoom), nil
	}
	return World, nil
}

func (r Room) Clash() (uuid.UUID, bool) {
	id, ok := strings.CutPrefix(string(r), clashPrefix)
	if !ok {
		return uuid.Nil, false
	}
	clash, err := uuid.Parse(id)
	return clash, err == nil
}

// The world shows what is told in a flag's room too, never what is told in a clash's.
func (r Room) ToldInWorld() bool {
	_, clash := r.Clash()
	return !clash
}

// Wire is the flag whose room it is, or the clash whose room it is: both empty for the world.
func (r Room) Wire() (flag string, clash string) {
	if r == World {
		return "", ""
	}
	if id, ok := r.Clash(); ok {
		return "", id.String()
	}
	return string(r), ""
}

func (r Room) Admits(flag string) bool {
	return r == World || string(r) == flag
}

// Pledge is the flag an account plays for: no flag for an account that never pledged one, and closed once no player
// may play for it.
type Pledge struct {
	Flag   string
	Closed bool
}

type Flags interface {
	Flag(ctx context.Context, account AccountID) (Pledge, error)
	TemporaryFlag(ctx context.Context, account AccountID) (string, error)
}

// Writer is whether an account writes in a room another module opened. Nobody writes in a room nobody opened.
type Writer struct {
	Writes bool
	Closed bool
}

// Writers are the chat's own record of who writes in a room another module opened, as it told the chat.
type Writers interface {
	Writer(ctx context.Context, room Room, account AccountID) (Writer, error)
}

// Only the accounts that play for a flag read and write in its room. Anyone signed in reads a clash's room, and only
// its writers write there, until it closes.
type Rooms struct {
	flags   Flags
	writers Writers
}

func NewRooms(flags Flags, writers Writers) Rooms {
	return Rooms{flags: flags, writers: writers}
}

func (r Rooms) EntryError(ctx context.Context, account AccountID, room Room) error {
	_, err := r.entered(ctx, account, room)
	return err
}

// SpeakError refuses a message or a reaction in a room the account reads but may not write in.
func (r Rooms) SpeakError(ctx context.Context, account AccountID, room Room) error {
	pledge, err := r.entered(ctx, account, room)
	if err != nil {
		return err
	}
	if _, ok := room.Clash(); ok {
		return r.writerError(ctx, room, account)
	}
	if room != World && pledge.Closed {
		return fmt.Errorf("%w: %q", ErrRoomClosed, room)
	}
	return nil
}

// Access refuses an account that may not read the room, and says whether it may write there and whether the room
// closed for good.
func (r Rooms) Access(ctx context.Context, account AccountID, room Room) (Access, error) {
	pledge, err := r.entered(ctx, account, room)
	if err != nil {
		return Access{}, err
	}
	if _, ok := room.Clash(); ok {
		writer, err := r.writers.Writer(ctx, room, account)
		if err != nil {
			return Access{}, fmt.Errorf("failed to read whether the caller writes in %s: %w", room, err)
		}
		return Access{MayWrite: account != NoAccount && writer.Writes && !writer.Closed, Closed: writer.Closed}, nil
	}
	if account == NoAccount {
		return Access{}, nil
	}
	return Access{MayWrite: room == World || !pledge.Closed}, nil
}

type Access struct {
	MayWrite bool
	Closed   bool
}

func (r Rooms) writerError(ctx context.Context, room Room, account AccountID) error {
	writer, err := r.writers.Writer(ctx, room, account)
	if err != nil {
		return fmt.Errorf("failed to read whether the caller writes in %s: %w", room, err)
	}
	if writer.Closed {
		return fmt.Errorf("%w: %s", ErrRoomClosed, room)
	}
	if !writer.Writes {
		return fmt.Errorf("%w: %s", ErrNotWriter, room)
	}
	return nil
}

func (r Rooms) entered(ctx context.Context, account AccountID, room Room) (Pledge, error) {
	if room == World {
		return Pledge{}, nil
	}
	if account == NoAccount {
		return Pledge{}, ErrNoAccount
	}
	if _, ok := room.Clash(); ok {
		return Pledge{}, nil
	}

	pledge, err := r.flags.Flag(ctx, account)
	if err != nil {
		return Pledge{}, fmt.Errorf("failed to read the flag the caller plays for: %w", err)
	}
	if !room.Admits(pledge.Flag) {
		return Pledge{}, fmt.Errorf("%w: %q", ErrNotInRoom, room)
	}
	return pledge, nil
}
