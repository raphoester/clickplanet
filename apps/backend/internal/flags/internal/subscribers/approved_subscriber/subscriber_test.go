package approved_subscriber_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/flags/internal/subscribers/approved_subscriber"
)

type opener struct{ opened []string }

func (o *opener) Execute(_ context.Context, id string) error {
	o.opened = append(o.opened, id)
	return nil
}

func TestOnlyAnOrdinaryApprovalCanReleaseHeldTime(t *testing.T) {
	useCase := &opener{}
	subscriber := approved_subscriber.New(useCase, slog.New(slog.DiscardHandler))
	require.NoError(t, subscriber.Handle(t.Context(), &flagsv1.SubmissionApproved{SubmissionId: "reversed", ReversedRejection: true}))
	require.Empty(t, useCase.opened)
	require.NoError(t, subscriber.Handle(t.Context(), &flagsv1.SubmissionApproved{SubmissionId: "ordinary"}))
	require.Equal(t, []string{"ordinary"}, useCase.opened)
}
