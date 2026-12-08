package get_rules_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/get_rules_handler"
)

type stubQuery struct {
	answer *flagmissionsv1.GetRulesResponse
}

func (s stubQuery) Rules(context.Context) (*flagmissionsv1.GetRulesResponse, error) {
	return s.answer, nil
}

func TestTheOperatorReadsTheRulesUnstored(t *testing.T) {
	answer := &flagmissionsv1.GetRulesResponse{Rules: &flagmissionsv1.Rules{GoalPercent: 30}}

	res, err := get_rules_handler.New(stubQuery{answer: answer}).GetRules(t.Context(), connect.NewRequest(&flagmissionsv1.GetRulesRequest{}))

	require.NoError(t, err)
	assert.True(t, proto.Equal(answer, res.Msg))
	assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
}
