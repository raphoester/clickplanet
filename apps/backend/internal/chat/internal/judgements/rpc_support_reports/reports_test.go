package rpc_support_reports_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	supportv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/support/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/judgements/rpc_support_reports"
)

type support struct {
	asked []*supportv1.InternalDecideReportRequest
	err   error
}

func (s *support) GetReport(
	context.Context, *connect.Request[supportv1.GetReportRequest],
) (*connect.Response[supportv1.GetReportResponse], error) {
	return nil, connect.NewError(connect.CodeNotFound, errors.New("no report"))
}

func (s *support) DecideReport(
	_ context.Context, req *connect.Request[supportv1.InternalDecideReportRequest],
) (*connect.Response[supportv1.InternalDecideReportResponse], error) {
	s.asked = append(s.asked, req.Msg)
	if s.err != nil {
		return nil, s.err
	}
	return connect.NewResponse(&supportv1.InternalDecideReportResponse{}), nil
}

var closing = judgements.Closing{
	Report: judgements.ReportID{15: 1}, Verdict: judgements.Dismissed, Comment: "Claude judge: no offence: banter",
}

func TestAClosingIsAskedUnderTheReportsIDInSupportsWords(t *testing.T) {
	asked := &support{}

	require.NoError(t, rpc_support_reports.New(asked).Close(t.Context(), closing))

	require.Len(t, asked.asked, 1)
	assert.True(t, proto.Equal(&supportv1.InternalDecideReportRequest{
		ReportId: "00000000-0000-0000-0000-000000000001", Outcome: supportv1.ReportOutcome_REPORT_OUTCOME_DISMISSED,
		Comment: "Claude judge: no offence: banter",
	}, asked.asked[0]), "%v", asked.asked[0])
}

func TestARefusalForGoodIsTold(t *testing.T) {
	for _, code := range []connect.Code{connect.CodeFailedPrecondition, connect.CodeInvalidArgument} {
		refusing := &support{err: connect.NewError(code, errors.New("no"))}

		require.ErrorIs(t, rpc_support_reports.New(refusing).Close(t.Context(), closing), judgements.ErrUnclosable, code)
	}
}

func TestAnyOtherErrorIsNoAnswer(t *testing.T) {
	err := rpc_support_reports.New(&support{err: connect.NewError(connect.CodeUnavailable, errors.New("down"))}).
		Close(t.Context(), closing)

	require.Error(t, err)
	assert.NotErrorIs(t, err, judgements.ErrUnclosable)
}
