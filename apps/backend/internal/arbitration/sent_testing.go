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
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/decisions/usecases/arbitrate_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpanthropic"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpopenai"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

// The body the selected API receives for a request a game module sends, with the task's settings.
func SentBody(t *testing.T, request *arbitrationv1.ArbitrateRequest, task TaskConfig) []byte {
	t.Helper()

	settings := task.settings()
	config := Config{Defaults: task, Provider: openAI}
	if task.Model != cpopenai.DefaultModel {
		config.Provider = anthropic
	}
	require.NoError(t, config.validateTask(settings))
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		body = read
		w.Header().Set("Content-Type", "application/json")
		if config.Provider == anthropic {
			_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",` +
				`"content":[{"type":"text","text":"{}"}],"stop_reason":"end_turn",` +
				`"usage":{"input_tokens":1,"output_tokens":1}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"resp_1","status":"completed","model":"gpt-6-luna",` +
			`"output":[{"type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"{}"}]}],` +
			`"usage":{"input_tokens":1,"output_tokens":1}}`))
	}))
	t.Cleanup(server.Close)
	config.OpenAI = cpopenai.Config{APIKey: "test-key", BaseURL: server.URL}       //nolint:gosec // a fake API's key.
	config.Anthropic = cpanthropic.Config{APIKey: "test-key", BaseURL: server.URL} //nolint:gosec // a fake API's key.
	model, err := modelOf(config)
	require.NoError(t, err)

	named := decisions.Task(request.GetTaskName())
	store := decisions.NewMemoryStore()
	handler := arbitrate_handler.New(arbitrate_usecase.New(
		decisions.NewDesk(map[decisions.Task]decisions.Settings{named: settings}, store),
		model, store, cptime.SystemClock{}))
	response, err := handler.Arbitrate(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	require.NotNil(t, response.Msg.GetAnswered())
	return body
}
