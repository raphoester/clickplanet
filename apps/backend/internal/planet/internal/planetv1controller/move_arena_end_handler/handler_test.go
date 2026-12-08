package move_arena_end_handler_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/arenas"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/planetv1controller/move_arena_end_handler"
)

var endsAt = time.Date(2026, 12, 7, 21, 0, 0, 0, time.UTC)

type moving struct {
	asked []arenas.Moving
	err   error
}

func (m *moving) Execute(_ context.Context, id arenas.ID, endsAt time.Time) (arenas.Moving, bool, error) {
	m.asked = append(m.asked, arenas.Moving{ID: id, EndsAt: endsAt})
	return arenas.Moving{ID: id, EndsAt: endsAt}, m.err == nil, m.err
}

func moveEnd(useCase *moving, req *planetv1.MoveArenaEndRequest) error {
	_, err := move_arena_end_handler.New(useCase).MoveArenaEnd(context.Background(), connect.NewRequest(req))
	return err //nolint:wrapcheck // the handler's answer, as the caller reads it.
}

func TestAnEndMovedAnswersEmpty(t *testing.T) {
	useCase := &moving{}

	require.NoError(t, moveEnd(useCase, &planetv1.MoveArenaEndRequest{ArenaId: "battle", EndsAt: timestamppb.New(endsAt)}))

	assert.Equal(t, []arenas.Moving{{ID: "battle", EndsAt: endsAt}}, useCase.asked)
}

func TestARefusalIsAFailedPrecondition(t *testing.T) {
	useCase := &moving{err: fmt.Errorf("%w: later", arenas.ErrRefused)}

	err := moveEnd(useCase, &planetv1.MoveArenaEndRequest{ArenaId: "battle", EndsAt: timestamppb.New(endsAt)})

	assert.Equal(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
}

func TestAFailureIsNoRefusal(t *testing.T) {
	useCase := &moving{err: errors.New("postgres is down")}

	err := moveEnd(useCase, &planetv1.MoveArenaEndRequest{ArenaId: "battle", EndsAt: timestamppb.New(endsAt)})

	require.Error(t, err)
	assert.NotEqual(t, connect.CodeFailedPrecondition, connect.CodeOf(err))
}

func TestABadIDOrNoEndIsAnInvalidArgument(t *testing.T) {
	useCase := &moving{}

	for name, req := range map[string]*planetv1.MoveArenaEndRequest{
		"no id":     {EndsAt: timestamppb.New(endsAt)},
		"the world": {ArenaId: "world", EndsAt: timestamppb.New(endsAt)},
		"no end":    {ArenaId: "battle"},
	} {
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(moveEnd(useCase, req)), name)
	}
	assert.Empty(t, useCase.asked)
}
