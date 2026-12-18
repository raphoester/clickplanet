package evals

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

var (
	ErrInvalid     = errors.New("invalid evaluation request")
	ErrMissing     = errors.New("evaluation not found")
	ErrChanged     = errors.New("the review has changed, reload it")
	ErrUnavailable = errors.New("evaluation unavailable")
)

type Config struct {
	Enabled            bool
	MonthlyDollars     float64
	ArbitrationDollars float64
	MaxRunDollars      float64
	AdvicePerHour      int
	FlagSubmission     Advice
	ChatReport         Advice
	CheatingReport     Advice
}

type Advice struct {
	Model            string
	DailySample      int
	CalibrationLimit int
}

func (c Config) advice(task v1.Task) Advice {
	switch task {
	case flags:
		return c.FlagSubmission
	case chat:
		return c.ChatReport
	case cheating:
		return c.CheatingReport
	}
	return Advice{}
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if !positive(c.ArbitrationDollars) || c.MonthlyDollars > c.ArbitrationDollars ||
		!positive(c.MonthlyDollars) || !positive(c.MaxRunDollars) || c.MaxRunDollars > c.MonthlyDollars ||
		c.AdvicePerHour < 1 || c.AdvicePerHour > 60 {
		return fmt.Errorf("%w: check arbitrationDollars, monthlyDollars, maxRunDollars and advicePerHour", ErrInvalid)
	}
	for _, task := range []v1.Task{flags, chat, cheating} {
		a := c.advice(task)
		if _, err := calls.PriceOf(a.Model); err != nil {
			return fmt.Errorf("%s opinion: %w", task, err)
		}
		if a.CalibrationLimit < 0 || a.CalibrationLimit > 20 {
			return fmt.Errorf("%w: bad calibration size for %s", ErrInvalid, task)
		}
		if a.DailySample < 0 || a.DailySample > 20 || (task == cheating && a.DailySample != 0) {
			return fmt.Errorf("%w: bad daily sample for %s", ErrInvalid, task)
		}
	}
	return nil
}

func positive(n float64) bool { return n > 0 && !math.IsInf(n, 0) && !math.IsNaN(n) }

type Model interface {
	Ask(context.Context, calls.Settings, calls.Question) (calls.Reply, error)
}

type Service struct {
	db       cppg.Conn
	model    Model
	clock    cptime.Clock
	config   Config
	settings map[calls.Task]calls.Settings
}

func New(db cppg.Conn, model Model, clock cptime.Clock, config Config, settings map[calls.Task]calls.Settings) *Service {
	return &Service{db: db, model: model, clock: clock, config: config, settings: settings}
}

func taskName(task v1.Task) calls.Task {
	switch task {
	case flags:
		return calls.FlagSubmission
	case chat:
		return calls.ChatReport
	}
	return "cheating_report"
}

type policy struct {
	Model        string
	Effort       string
	MaxTokens    int64
	Instructions []calls.Instruction
	Schema       string
}

func (p policy) settings() calls.Settings {
	return calls.Settings{Model: p.Model, Effort: p.Effort, MaxTokens: p.MaxTokens, Timeout: time.Minute, Retries: 0}
}

func (p policy) fingerprint() string {
	// Structs with primitive fields only, deterministic order.
	encoded, _ := json.Marshal(p)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func instructionsOf(in []*v1.Instruction) []calls.Instruction {
	out := make([]calls.Instruction, 0, len(in))
	for _, i := range in {
		out = append(out, calls.Instruction{Text: i.GetText(), Cached: i.GetCached()})
	}
	return out
}

func (s *Service) current(ctx context.Context, task v1.Task) (policy, error) {
	var raw []byte
	err := s.db.On(ctx).QueryRowContext(ctx, `SELECT policy FROM eval_policies WHERE task=$1`, int32(task)).Scan(&raw)
	if err != nil {
		return policy{}, fmt.Errorf("read active policy: %w", err)
	}
	var p policy
	if err := json.Unmarshal(raw, &p); err != nil {
		return policy{}, fmt.Errorf("read active policy content: %w", err)
	}
	return p, nil
}

func parseID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%w: expected a case or run id", ErrInvalid)
	}
	return parsed, nil
}

func monthStart(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}
