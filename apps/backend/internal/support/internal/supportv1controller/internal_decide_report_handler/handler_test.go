package internal_decide_report_handler_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/decisions/usecases/decide_report_usecase"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/notes"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/reports"
	"github.com/raphoester/clickplanet.lol-backend/internal/support/internal/supportv1controller/internal_decide_report_handler"
)

type deciding struct {
	in  []decide_report_usecase.In
	err error
}

func (d *deciding) Execute(_ context.Context, in decide_report_usecase.In) (time.Time, error) {
	d.in = append(d.in, in)
	return time.Time{}, d.err
}

func request() *supportv1.InternalDecideReportRequest {
	return &supportv1.InternalDecideReportRequest{
		ReportId: "00000000-0000-0000-0000-000000000001", Outcome: supportv1.ReportOutcome_REPORT_OUTCOME_ACTED,
		Comment: "Claude judge: offence 1 (chat): a slur",
	}
}

func decide(t *testing.T, useCase *deciding, req *supportv1.InternalDecideReportRequest) error {
	t.Helper()

	_, err := internal_decide_report_handler.New(useCase).DecideReport(t.Context(), connect.NewRequest(req))
	return err //nolint:wrapcheck // the tests read the code.
}

func TestACallDecidesItsReportOnce(t *testing.T) {
	useCase := &deciding{}

	require.NoError(t, decide(t, useCase, request()))

	assert.Equal(t, []decide_report_usecase.In{{
		Report: reports.ReportID{15: 1}, Outcome: decisions.OutcomeActed,
		Comment: "Claude judge: offence 1 (chat): a slur", Once: true,
	}}, useCase.in)
}

func TestAReportDecidedAlreadyAnswersAsTheFirstCallDid(t *testing.T) {
	err := decide(t, &deciding{err: fmt.Errorf("refused: %w", decisions.ErrDecidedAlready)}, request())

	require.NoError(t, err, "made again, or after the operator: the decision kept stays")
}

func TestErrorsMapToTheirCodes(t *testing.T) {
	for cause, code := range map[error]connect.Code{
		decisions.ErrUnknownReport:  connect.CodeFailedPrecondition,
		decisions.ErrUnknownOutcome: connect.CodeInvalidArgument,
		notes.ErrInvalidText:        connect.CodeInvalidArgument,
		assert.AnError:              connect.CodeUnknown,
	} {
		err := decide(t, &deciding{err: fmt.Errorf("refused: %w", cause)}, request())

		assert.Equal(t, code, connect.CodeOf(err), cause.Error())
	}
}

func TestAnIDThatIsNotAReportIsRefusedBeforeTheUseCase(t *testing.T) {
	useCase := &deciding{}
	req := request()
	req.ReportId = "not-a-report"

	err := decide(t, useCase, req)

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.Empty(t, useCase.in)
}
