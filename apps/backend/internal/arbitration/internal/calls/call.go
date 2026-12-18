package calls

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type CallID uuid.UUID

func CallIDOf(value string) (CallID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return CallID{}, fmt.Errorf("%w: %w", ErrBadCallID, err)
	}
	return CallID(id), nil
}

func (id CallID) String() string { return uuid.UUID(id).String() }

// The game module's id of a case: the record's one link to a person.
type Subject string

type Origin string

const (
	Live       Origin = "live"
	Backfilled Origin = "backfilled"
)

type Instruction struct {
	Text   string
	Cached bool
}

var (
	ErrBadCallID   = errors.New("a bad call id")
	ErrUnknownCall = errors.New("no such call")
	ErrNoSubject   = errors.New("no subject")
	ErrNoContent   = errors.New("no content")
	ErrBadSchema   = errors.New("an answer schema that is not JSON")
	ErrInvalidCall = errors.New("an invalid call")
)

// What a game module asks of a task's model.
type Question struct {
	Task         Task
	Subject      Subject
	Instructions []Instruction
	Content      *arbitrationv1.Content
	Schema       string
	// The game’s anonymized decision inputs. Never part of the model request.
	ReplayContext []byte
}

func (q Question) Validate() error {
	switch {
	case !q.Task.known():
		return fmt.Errorf("%w: %q", ErrUnknownTask, string(q.Task))
	case q.Subject == "":
		return ErrNoSubject
	case len(q.Content.GetBlocks()) == 0:
		return ErrNoContent
	case !json.Valid([]byte(q.Schema)):
		return ErrBadSchema
	}
	return nil
}

type Ending string

const (
	Finished Ending = "finished"
	Refused  Ending = "refused"
	Stopped  Ending = "stopped"
)

// What the API answered: its whole answer as JSON, and what the game module reads of it.
type Reply struct {
	Raw        string
	StopReason string
	Category   string
	Text       string
	Texted     bool
	Usage      Usage
}

func (r Reply) Ending() Ending {
	switch r.StopReason {
	case "refusal":
		return Refused
	case "end_turn":
		return Finished
	default:
		return Stopped
	}
}

type Call struct {
	snapshot Snapshot
}

type Snapshot struct {
	ID            CallID
	Task          Task
	Subject       Subject
	Origin        Origin
	Model         string
	Effort        string
	MaxTokens     int64
	Instructions  []Instruction
	Content       *arbitrationv1.Content
	Schema        string
	Answer        string
	ReplayContext []byte
	StopReason    string
	Usage         Usage
	Dollars       float64
	AskedAt       time.Time
	AnsweredAt    time.Time
	// Zero while the content is kept.
	ErasedAt time.Time
}

// A call the API answered, recorded as sent and answered.
func Answered(id CallID, asked Question, settings Settings, reply Reply, askedAt, answeredAt time.Time) (Call, error) {
	price, err := PriceOf(settings.Model)
	if err != nil {
		return Call{}, err
	}
	return Snapshot{
		ID: id, Task: asked.Task, Subject: asked.Subject, Origin: Live,
		Model: settings.Model, Effort: settings.Effort, MaxTokens: settings.MaxTokens,
		Instructions: asked.Instructions, Content: asked.Content, Schema: asked.Schema,
		Answer: reply.Raw, StopReason: reply.StopReason, Usage: reply.Usage, Dollars: price.Dollars(reply.Usage),
		AskedAt: askedAt, AnsweredAt: answeredAt, ReplayContext: asked.ReplayContext,
	}.Restore()
}

// The content and the answer removed for good; the facts stay.
func (c Call) Erased(at time.Time) Call {
	if !c.snapshot.ErasedAt.IsZero() {
		return c
	}
	c.snapshot.Content, c.snapshot.Answer, c.snapshot.ErasedAt = &arbitrationv1.Content{}, "", at
	c.snapshot.ReplayContext = nil
	return c
}

func (c Call) TakeSnapshot() Snapshot {
	kept := c.snapshot
	kept.Content = proto.CloneOf(c.snapshot.Content)
	kept.ReplayContext = slices.Clone(c.snapshot.ReplayContext)
	kept.Instructions = slices.Clone(c.snapshot.Instructions)
	return kept
}

func (s Snapshot) Restore() (Call, error) {
	switch {
	case s.ID == CallID{}:
		return Call{}, fmt.Errorf("%w: no id", ErrInvalidCall)
	case !s.Task.known():
		return Call{}, fmt.Errorf("%w: %w: %q", ErrInvalidCall, ErrUnknownTask, string(s.Task))
	case s.Subject == "":
		return Call{}, fmt.Errorf("%w: %w", ErrInvalidCall, ErrNoSubject)
	case s.Origin != Live && s.Origin != Backfilled:
		return Call{}, fmt.Errorf("%w: an unknown origin %q", ErrInvalidCall, string(s.Origin))
	case s.Origin == Live && s.Model == "":
		return Call{}, fmt.Errorf("%w: a live call with %w", ErrInvalidCall, ErrNoModel)
	case s.AskedAt.IsZero() || s.AnsweredAt.Before(s.AskedAt):
		return Call{}, fmt.Errorf("%w: no time, or an answer before the question", ErrInvalidCall)
	case s.Content == nil:
		return Call{}, fmt.Errorf("%w: %w", ErrInvalidCall, ErrNoContent)
	}
	s.Content = proto.CloneOf(s.Content)
	s.ReplayContext = slices.Clone(s.ReplayContext)
	s.Instructions = slices.Clone(s.Instructions)
	return Call{snapshot: s}, nil
}

var (
	ErrRejected    = errors.New("the API refused the request")
	ErrUnavailable = errors.New("the model could not be asked")
)
