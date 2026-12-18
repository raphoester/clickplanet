package comparison

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	v1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

func run(ctx context.Context, s server, o Options, w io.Writer) error {
	results, err := compare(ctx, s, o)
	return errors.Join(err, Display(w, results))
}

type stubServer struct {
	seen   []*v1.StartEvaluationRunRequest
	drift  bool
	status string
}

func (s *stubServer) start(_ context.Context, req *v1.StartEvaluationRunRequest) (*v1.EvaluationRun, error) {
	s.seen = append(s.seen, proto.CloneOf(req))
	candidate := "private-proposal"
	if req.GetInstructions()[0].GetText() == "base" {
		candidate = "private-base"
	}
	active := "private-base"
	if s.drift {
		active = "old-deployment"
	}
	r := &v1.EvaluationRun{Id: req.GetId(), BasePolicy: active, CandidatePolicy: candidate, Status: "preview", Calls: 6, Cases: 1, Holdout: 1, MaxDollars: req.GetMaxDollars()}
	if !req.GetDryRun() {
		r.Status = s.status
		r.Complete = 6
		r.Baseline = &v1.Score{Total: 3, Correct: 2}
		r.Candidate = &v1.Score{Total: 3, Correct: 3}
		r.Flips = []*v1.ChangedCase{{Id: "secret-case"}}
		r.Model = "secret"
	}
	return r, nil
}

func (*stubServer) result(context.Context, string) (*v1.EvaluationRun, error) {
	panic("unexpected poll")
}

func repo(t *testing.T, flag, chat, moderation string) string {
	t.Helper()
	dir := t.TempDir()
	for path, body := range map[string]string{
		flagPath: flag, chatPath: chat, moderationPath: moderation,
		configPath: `arbitration:
  tasks:
    flagSubmission: {model: claude-haiku-5-5, maxTokens: 4000, effort: medium}
    chatReport: {model: claude-haiku-5-5, maxTokens: 4000, effort: medium}
  anthropic:
    apiKey: env://SECRET
`,
	} {
		file := filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o700))
		require.NoError(t, os.WriteFile(file, []byte(body), 0o600))
	}
	return dir
}

func TestNoComparisonUnlessThePolicyChanges(t *testing.T) {
	base := repo(t, "base", "base", "policy")
	var output bytes.Buffer
	s := &stubServer{}
	o := Options{Task: "all", Mode: "gate", Base: base, Root: base, Key: "pr-1", Dollars: 1}
	require.NoError(t, run(t.Context(), s, o, &output))
	require.Empty(t, s.seen)
	o.Root = repo(t, "brand new secret instructions", "base", "policy")
	s.status = "pass"
	for range 2 {
		require.NoError(t, run(t.Context(), s, o, &output))
	}
	require.Len(t, s.seen, 6)
	require.True(t, s.seen[0].GetDryRun())
	require.True(t, s.seen[1].GetDryRun())
	require.False(t, s.seen[2].GetDryRun())
	require.Equal(t, s.seen[2].GetId(), s.seen[5].GetId())
	require.Equal(t, "private-base", s.seen[2].GetBasePolicy())
	require.Equal(t, v1.Task_TASK_FLAG_SUBMISSION, s.seen[2].GetTask())
	require.NotContains(t, output.String(), "secret")
	require.NotContains(t, output.String(), "private")
	require.NotContains(t, output.String(), s.seen[2].GetId())
	require.Contains(t, output.String(), "3/3 matched")
	for _, s.status = range []string{"fail", "incomplete", "tuning", "secret-unknown"} {
		require.Error(t, run(t.Context(), s, o, &output))
	}
	require.NotContains(t, output.String(), "secret")
}

func TestDryRunAndDriftCannotSpendAndModerationIsCached(t *testing.T) {
	s := &stubServer{drift: true}
	var output bytes.Buffer
	o := Options{Task: "chat", Mode: "preview", Base: repo(t, "base", "base", "policy"), Root: repo(t, "base", "base", "new policy"), Dollars: 1}
	require.NoError(t, run(t.Context(), s, o, &output))
	require.Len(t, s.seen, 1)
	require.True(t, s.seen[0].GetDryRun())
	require.Equal(t, "# The moderation policy\n\nnew policy", s.seen[0].GetInstructions()[1].GetText())
	require.True(t, s.seen[0].GetInstructions()[1].GetCached())
	o.Mode = "gate"
	require.ErrorContains(t, run(t.Context(), s, o, &output), "differs")
	for _, req := range s.seen {
		require.True(t, req.GetDryRun())
	}
}

func TestCannotReadAProposalOutsideItsCheckout(t *testing.T) {
	dir := repo(t, "base", "base", "policy")
	link := filepath.Join(dir, flagPath)
	require.NoError(t, os.Remove(link))
	require.NoError(t, os.Symlink(filepath.Join(repo(t, "secret", "other", "policy"), flagPath), link))
	_, err := readPolicy(dir, "flags")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "secret")
}
