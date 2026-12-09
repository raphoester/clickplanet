package log_reports_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/chat/internal/log_reports"
	"github.com/raphoester/countryclicker-backend/internal/chat/internal/message"
)

type reports struct {
	message.Store

	answer message.Reported
	err    error
}

func (r reports) Report(context.Context, message.Report) (message.Reported, error) {
	return r.answer, r.err
}

func TestAReportIsLoggedAtWarnOnceWithWhoAndWhere(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	reported := message.Reported{Room: message.Room(uuid.New()), Sender: message.Guest(uuid.New()), First: true}
	report := message.Report{Message: message.ID(uuid.New()), Reporter: message.Guest(uuid.New())}

	answer, err := log_reports.New(reports{answer: reported}, logger).Report(t.Context(), report)

	require.NoError(t, err)
	assert.Equal(t, reported, answer)
	line := out.String()
	assert.Equal(t, 1, strings.Count(line, "\n"))
	for _, want := range []string{
		"level=WARN", `msg="chat message reported"`, "message=" + report.Message.String(),
		"room=" + reported.Room.String(), "sender=" + reported.Sender.String(), "reporter=" + report.Reporter.String(),
	} {
		assert.Contains(t, line, want)
	}
}

func TestASecondReportByTheSameGuestAndARefusedOneLogNothing(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&out, nil))

	_, err := log_reports.New(reports{answer: message.Reported{}}, logger).Report(t.Context(), message.Report{})
	require.NoError(t, err)
	_, err = log_reports.New(reports{err: message.ErrNotKept}, logger).Report(t.Context(), message.Report{})
	require.ErrorIs(t, err, message.ErrNotKept)

	assert.Empty(t, out.String())
}
