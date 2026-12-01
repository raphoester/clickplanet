package rpc_flags_waiting_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	flagsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/flags/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences"
	"github.com/raphoester/clickplanet.lol-backend/internal/promo/internal/audiences/rpc_flags_waiting"
)

type flags struct {
	asked []time.Time
	err   error
}

func (f *flags) ListUnpaidSubmissions(
	_ context.Context, req *connect.Request[flagsv1.ListUnpaidSubmissionsRequest],
) (*connect.Response[flagsv1.ListUnpaidSubmissionsResponse], error) {
	f.asked = append(f.asked, req.Msg.GetApprovedAfter().AsTime())
	if f.err != nil {
		return nil, f.err
	}
	return connect.NewResponse(&flagsv1.ListUnpaidSubmissionsResponse{Submissions: []*flagsv1.UnpaidSubmission{
		{
			Id: "s-2", AccountId: ada.String(), Name: "Kurdistan", PictureUrl: "https://media.test/2.png",
			ApprovedAt: timestamppb.New(now.Add(-time.Hour)),
		},
		{
			Id: "s-1", AccountId: ada.String(), Name: "Rennes", PictureUrl: "https://media.test/1.png",
			ApprovedAt: timestamppb.New(now.Add(-48 * time.Hour)),
		},
		{
			Id: "s-3", AccountId: bob.String(), Name: "Nantes", PictureUrl: "https://media.test/3.png",
			ApprovedAt: timestamppb.New(now.Add(-time.Minute)),
		},
	}}), nil
}

var (
	now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ada = audiences.AccountID{15: 1}
	bob = audiences.AccountID{15: 2}
)

func TestTheFlagsThatWaitInTheLast30DaysAreTheirFoundersItems(t *testing.T) {
	asked := &flags{}
	audience := rpc_flags_waiting.New(asked, "https://clickplanet.test")

	members, err := audience.Members(t.Context(), now)
	require.NoError(t, err)

	assert.Equal(t, []time.Time{now.Add(-30 * 24 * time.Hour)}, asked.asked)
	require.Len(t, members, 2)
	names := func(items []audiences.Item) []string {
		read := make([]string, 0, len(items))
		for _, item := range items {
			read = append(read, item.Name())
		}
		return read
	}
	assert.Equal(t, []string{"Kurdistan", "Rennes"}, names(members[ada]), "the newest first, as flags answers")
	assert.Equal(t, []string{"Nantes"}, names(members[bob]))

	first := members[ada][0]
	assert.Equal(t, audiences.ItemID("s-2"), first.ID())
	assert.Equal(t, "https://media.test/2.png", first.Picture())
	assert.Equal(t, "https://clickplanet.test/play?submission=s-2", first.Link())
	assert.True(t, first.JoinedAt().Equal(now.Add(-time.Hour)), "an item joins at its approval")
	assert.Equal(t, "https://clickplanet.test/play?flags=mine", audience.More())
}

func TestAFlagsModuleThatFailsFailsTheRead(t *testing.T) {
	_, err := rpc_flags_waiting.New(&flags{err: assert.AnError}, "https://clickplanet.test").Members(t.Context(), now)
	require.ErrorIs(t, err, assert.AnError)
}
