package decisions

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type DecisionID uuid.UUID

func DecisionIDOf(value string) (DecisionID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return DecisionID{}, fmt.Errorf("%w: %w", ErrBadDecisionID, err)
	}
	return DecisionID(id), nil
}

func (id DecisionID) String() string { return uuid.UUID(id).String() }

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
	ErrLongNote        = errors.New("note exceeds 500 characters")
	ErrBadDecisionID   = errors.New("a bad decision id")
	ErrUnknownDecision = errors.New("no such decision")
	ErrNoSubject       = errors.New("no subject")
	ErrNoContent       = errors.New("no content")
	ErrBadSchema       = errors.New("an answer schema that is not JSON")
	ErrInvalidDecision = errors.New("an invalid decision")
)

type Question struct {
	Task         Task
	Subject      Subject
	Instructions []Instruction
	Content      *arbitrationv1.Content
	Schema       string
}

func (q Question) Validate() error {
	switch {
	case !q.Task.Valid():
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

type Decision struct {
	snapshot Snapshot
}

type Snapshot struct {
	ID           DecisionID
	Task         Task
	Subject      Subject
	Origin       Origin
	Model        string
	Effort       string
	MaxTokens    int64
	Instructions []Instruction
	Content      *arbitrationv1.Content
	Schema       string
	Answer       string
	StopReason   string
	Usage        Usage
	Dollars      float64
	AskedAt      time.Time
	AnsweredAt   time.Time
	ErasedAt     time.Time
	MarkedAt     time.Time
	Note         string
	Learn        bool
}

func Answered(id DecisionID, asked Question, settings Settings, reply Reply, askedAt, answeredAt time.Time) (Decision, error) {
	price, err := PriceOf(settings.Model)
	if err != nil {
		return Decision{}, err
	}
	return Snapshot{
		ID: id, Task: asked.Task, Subject: asked.Subject, Origin: Live,
		Model: settings.Model, Effort: settings.Effort, MaxTokens: settings.MaxTokens,
		Instructions: asked.Instructions, Content: asked.Content, Schema: asked.Schema,
		Answer: reply.Raw, StopReason: reply.StopReason, Usage: reply.Usage, Dollars: price.Dollars(reply.Usage), AskedAt: askedAt, AnsweredAt: answeredAt,
	}.Restore()
}

func (c Decision) MarkedWrong(note string, learn bool, at time.Time) (Decision, *arbitrationv1.DecisionMarkedWrong, error) {
	if !c.snapshot.MarkedAt.IsZero() {
		return c, nil, nil
	}
	if utf8.RuneCountInString(note) > 500 {
		return c, nil, ErrLongNote
	}
	c.snapshot.MarkedAt, c.snapshot.Note, c.snapshot.Learn = at, note, learn
	return c, &arbitrationv1.DecisionMarkedWrong{
		DecisionId: c.snapshot.ID.String(), TaskName: string(c.snapshot.Task),
		Subject: string(c.snapshot.Subject), MarkedAt: timestamppb.New(at),
	}, nil
}

func (c Decision) Erased(at time.Time) Decision {
	if !c.snapshot.ErasedAt.IsZero() {
		return c
	}
	c.snapshot.Content, c.snapshot.Answer, c.snapshot.ErasedAt = &arbitrationv1.Content{}, "", at
	return c
}

func (c Decision) TakeSnapshot() Snapshot {
	kept := c.snapshot
	kept.Content = proto.CloneOf(c.snapshot.Content)
	kept.Instructions = slices.Clone(c.snapshot.Instructions)
	return kept
}

func (s Snapshot) Restore() (Decision, error) {
	switch {
	case s.ID == DecisionID{}:
		return Decision{}, fmt.Errorf("%w: no id", ErrInvalidDecision)
	case !s.Task.Valid():
		return Decision{}, fmt.Errorf("%w: %w: %q", ErrInvalidDecision, ErrUnknownTask, string(s.Task))
	case s.Subject == "":
		return Decision{}, fmt.Errorf("%w: %w", ErrInvalidDecision, ErrNoSubject)
	case s.Origin != Live && s.Origin != Backfilled:
		return Decision{}, fmt.Errorf("%w: an unknown origin %q", ErrInvalidDecision, string(s.Origin))
	case s.Origin == Live && s.Model == "":
		return Decision{}, fmt.Errorf("%w: a live decision with %w", ErrInvalidDecision, ErrNoModel)
	case s.AskedAt.IsZero() || s.AnsweredAt.Before(s.AskedAt):
		return Decision{}, fmt.Errorf("%w: no time, or an answer before the question", ErrInvalidDecision)
	case s.Content == nil:
		return Decision{}, fmt.Errorf("%w: %w", ErrInvalidDecision, ErrNoContent)
	}
	s.Content = proto.CloneOf(s.Content)
	s.Instructions = slices.Clone(s.Instructions)
	return Decision{snapshot: s}, nil
}

var (
	ErrInvalidRequest = errors.New("the API refused the request")
	ErrUnavailable    = errors.New("the model could not be asked")
)
