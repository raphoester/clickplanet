package open_quiz_handler_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	quizzesv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/quizzes/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/quizzes/internal/quizzes/usecases/open_quiz_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/quizzes/internal/quizzesv1controller/open_quiz_handler"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cptime"
)

type opened struct{ deadline time.Time }

func (o opened) Execute(context.Context, open_quiz_usecase.In) (open_quiz_usecase.Out, error) {
	return open_quiz_usecase.Out{Deadline: o.deadline, Window: 8 * time.Second}, nil
}

func TestReopeningReportsOnlyTheTimeStillLeft(t *testing.T) {
	clock := cptime.NewFixedClock(time.Unix(100, 0))
	handler := open_quiz_handler.New(opened{clock.Now().Add(8 * time.Second)}, clock)
	req := connect.NewRequest(&quizzesv1.OpenQuizRequest{Token: "a-quiz"})

	for _, left := range []int64{8_000, 3_000, 0} {
		res, err := handler.OpenQuiz(t.Context(), req)
		require.NoError(t, err)
		assert.InDelta(t, 8.0, res.Msg.GetAnswerSeconds(), 1e-9)
		assert.Equal(t, int64(108_000), res.Msg.GetDeadlineUnixMs())
		assert.Equal(t, new(left), res.Msg.LeftMs)
		clock.Advance(5 * time.Second)
	}
}
