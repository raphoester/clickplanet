package save_rules_handler_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	flagmissionsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flagmissions/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/flagmissionsv1controller/save_rules_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/flagmissions/internal/rules"
)

type stubUseCase struct {
	asked []*flagmissionsv1.Rules
	err   error
}

func (s *stubUseCase) Execute(_ context.Context, in *flagmissionsv1.Rules) error {
	s.asked = append(s.asked, in)
	return s.err
}

var in = &flagmissionsv1.Rules{GoalPercent: 40, LeastGoal: 300, MostGoal: 6_000, FewestPoints: 2, MostPoints: 8}

func TestTheOperatorsNumbersAreSaved(t *testing.T) {
	useCase := &stubUseCase{}

	_, err := save_rules_handler.New(useCase).SaveRules(t.Context(), connect.NewRequest(&flagmissionsv1.SaveRulesRequest{Rules: in}))

	require.NoError(t, err)
	require.Len(t, useCase.asked, 1)
	assert.True(t, proto.Equal(in, useCase.asked[0]))
}

func TestNumbersThatCannotPlayAreTheCallersFault(t *testing.T) {
	useCase := &stubUseCase{err: fmt.Errorf("%w: no", rules.ErrInvalidRules)}

	_, err := save_rules_handler.New(useCase).SaveRules(t.Context(), connect.NewRequest(&flagmissionsv1.SaveRulesRequest{Rules: in}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestAStoreThatFailsIsNotTheCallersFault(t *testing.T) {
	useCase := &stubUseCase{err: errors.New("postgres is gone")}

	_, err := save_rules_handler.New(useCase).SaveRules(t.Context(), connect.NewRequest(&flagmissionsv1.SaveRulesRequest{Rules: in}))

	assert.NotEqual(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
