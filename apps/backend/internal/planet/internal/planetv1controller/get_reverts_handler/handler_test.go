package get_reverts_handler_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_reverts_handler"
)

type stubQuery struct {
	asked []ledger.Caller
}

func (q *stubQuery) Reverts(_ context.Context, caller ledger.Caller) (*planetv1.GetRevertsResponse, error) {
	q.asked = append(q.asked, caller)
	return &planetv1.GetRevertsResponse{Reverts: []*planetv1.Revert{{RevertId: "the revert"}}}, nil
}

func TestTheRevertsOfThePlayerNamedComeBack(t *testing.T) {
	query := &stubQuery{}

	res, err := get_reverts_handler.New(query).GetReverts(t.Context(),
		connect.NewRequest(&planetv1.GetRevertsRequest{Scope: "2001:db8:1:2:3:4:5:6"}))
	require.NoError(t, err)

	assert.Equal(t, []ledger.Caller{{Scope: "2001:db8:1:2::/64"}}, query.asked, "an address is read as its scope")
	assert.Equal(t, "the revert", res.Msg.GetReverts()[0].GetRevertId())
}

func TestARequestThatNamesNoPlayerIsInvalidArgument(t *testing.T) {
	for name, req := range map[string]*planetv1.GetRevertsRequest{
		"no one": {},
		"both":   {Scope: "9.9.9.9", AccountId: "0b7e5b6c-8f3a-4d2e-9c1a-2f6d8e4b7a10"},
		"a bot":  {Scope: "bot"},
	} {
		t.Run(name, func(t *testing.T) {
			query := &stubQuery{}

			_, err := get_reverts_handler.New(query).GetReverts(t.Context(), connect.NewRequest(req))

			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.Empty(t, query.asked)
		})
	}
}
