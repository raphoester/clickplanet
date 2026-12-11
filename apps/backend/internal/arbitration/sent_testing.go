//go:build testing

package arbitration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/arbitrate_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/tasks"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/claude_model"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/calls/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// The body Anthropic's API receives for a request a game module sends, with the task's settings.
func SentBody(t *testing.T, request *arbitrationv1.ArbitrateRequest, task TaskConfig) []byte {
	t.Helper()

	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		body = read
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",` +
			`"content":[{"type":"text","text":"{}"}],"stop_reason":"end_turn",` +
			`"usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	t.Cleanup(server.Close)
	client, err := cpanthropic.NewClient(cpanthropic.Config{APIKey: "sk-ant-test", BaseURL: server.URL}) //nolint:gosec // a fake API's key.
	require.NoError(t, err)
	settings := task.settings()
	require.NoError(t, settings.Validate())

	named, err := tasks.Of(request.GetTask())
	require.NoError(t, err)
	handler := arbitrate_handler.New(arbitrate_usecase.New(
		calls.NewDesk(map[calls.Task]calls.Settings{named: settings}, map[calls.Task]calls.Limiter{}),
		claude_model.New(client), calls.NewMemoryStore(), cptime.SystemClock{}))
	_, err = handler.Arbitrate(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	return body
}
