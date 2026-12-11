package get_shared_scope_takes_handler_test

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/get_shared_scope_takes_handler"
)

type unread struct{ t *testing.T }

func (u unread) SharedScopeTakes(ledger.AccountID) (*planetv1.GetSharedScopeTakesResponse, error) {
	u.t.Error("a bad id reads nothing")
	return &planetv1.GetSharedScopeTakesResponse{}, nil
}

func TestABadIDIsInvalid(t *testing.T) {
	_, err := get_shared_scope_takes_handler.New(unread{t: t}).GetSharedScopeTakes(t.Context(),
		connect.NewRequest(&planetv1.GetSharedScopeTakesRequest{AccountId: "ana"}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	assert.ErrorIs(t, err, ledger.ErrInvalidAccount)
}
