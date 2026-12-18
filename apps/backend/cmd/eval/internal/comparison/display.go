package comparison

import (
	"fmt"
	"io"
	"strings"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

// An allowlist, including the status. Never print model output, IDs, case text, credentials or provider errors.
func Display(out io.Writer, reports []Report) error {
	for _, r := range reports {
		if r.unchanged {
			if _, err := fmt.Fprintf(out, "%s · no prompt or model change · 0 calls\n", r.task); err != nil {
				return fmt.Errorf("report unchanged policy: %w", err)
			}
		}
		for _, data := range []*v1.EvaluationRun{r.preview, r.result} {
			if data != nil {
				if _, err := io.WriteString(out, counts(r.task, data)); err != nil {
					return fmt.Errorf("report evaluation counts: %w", err)
				}
			}
		}
	}
	return nil
}

func counts(task string, r *v1.EvaluationRun) string {
	out := &strings.Builder{}
	state := r.GetStatus()
	switch state {
	case "preview", "pass", "fail", "incomplete", "tuning":
	default:
		state = "unknown"
	}
	fmt.Fprintf(out, "%s · %s · %d cases · %d required · %d held out · %d exact penalties · %d calls · $%.2f limit\n",
		task, state, r.GetCases(), r.GetPinned(), r.GetHoldout(), r.GetExactSteps(), r.GetCalls(), r.GetMaxDollars())
	if state == "preview" {
		if r.GetBasePolicy() == r.GetCandidatePolicy() {
			out.WriteString("Proposed policy matches production.\n")
		} else {
			out.WriteString("Proposed policy differs from production.\n")
		}
		return out.String()
	}
	fmt.Fprintf(out, "%d complete · %d failed · %d cases worse · %d better · %d broken requirements · $%.4f\n",
		r.GetComplete(), r.GetFailed(), r.GetRegressions(), r.GetImprovements(), r.GetBrokenPins(), r.GetDollars())
	for _, arm := range []struct {
		name  string
		score *v1.Score
	}{{"current", r.GetBaseline()}, {"proposed", r.GetCandidate()}} {
		s := arm.score
		fmt.Fprintf(out, "%s · %d/%d matched · %d referrals · %d unsafe · %d wrong approvals · %d wrong rejections · %d wrong actions · %d missed actions · %d wrong steps · %d wrong mutes\n",
			arm.name, s.GetCorrect(), s.GetTotal(), s.GetDeferred(), s.GetUnsafe(), s.GetWrongApprovals(), s.GetWrongRejections(), s.GetWrongActions(), s.GetMissedActions(), s.GetWrongSteps(), s.GetWrongMutes())
	}
	return out.String()
}
