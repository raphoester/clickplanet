package calls

import (
	"encoding/json"
	"errors"
	"fmt"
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
	ErrBadCallID       = errors.New("a bad call id")
	ErrUnknownCall     = errors.New("no such call")
	ErrNoSubject       = errors.New("no subject")
	ErrNoContent       = errors.New("no content")
	ErrBadSchema       = errors.New("an answer schema that is not JSON")
	ErrInvalidCall     = errors.New("an invalid call")
	ErrRecordedAlready = errors.New("a subject recorded already")
)

// What a game module asks of a task's model.
type Question struct {
	Task         Task
	Subject      Subject
	Instructions []Instruction
	Content      *arbitrationv1.Content
	Schema       string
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
	ID           CallID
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
		AskedAt: askedAt, AnsweredAt: answeredAt,
	}.Restore()
}

var backfills = uuid.MustParse("6f0c6a51-6d38-4f7e-9b0e-2b8f5d0c4e17")

// A case judged before any record, from what the game module kept: never what was sent. Earlier is the subject's
// calls recorded already: one of them is ErrRecordedAlready.
func BackfilledCall(
	task Task, subject Subject, content *arbitrationv1.Content, answer string, decidedAt time.Time, earlier []Call,
) (Call, error) {
	if len(earlier) > 0 {
		return Call{}, ErrRecordedAlready
	}
	if !task.known() {
		return Call{}, fmt.Errorf("%w: %q", ErrUnknownTask, string(task))
	}
	return Snapshot{
		ID: CallID(uuid.NewSHA1(backfills, []byte(string(task)+":"+string(subject)))), Task: task, Subject: subject,
		Origin: Backfilled, Content: content, Answer: answer, AskedAt: decidedAt, AnsweredAt: decidedAt,
	}.Restore()
}

// The content and the answer removed for good; the facts stay.
func (c Call) Erased(at time.Time) Call {
	if !c.snapshot.ErasedAt.IsZero() {
		return c
	}
	c.snapshot.Content, c.snapshot.Answer, c.snapshot.ErasedAt = &arbitrationv1.Content{}, "", at
	return c
}

func (c Call) TakeSnapshot() Snapshot {
	kept := c.snapshot
	kept.Content = proto.CloneOf(c.snapshot.Content)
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
	return Call{snapshot: s}, nil
}

var (
	ErrRejected    = errors.New("the API refused the request")
	ErrUnavailable = errors.New("the model could not be asked")
)
