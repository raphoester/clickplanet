package make_cast_handler_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	clipsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/casts"
	"github.com/raphoester/clickplanet.lol-backend/internal/clips/internal/clipsv1controller/make_cast_handler"
)

var now = time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)

type useCase struct {
	cast    casts.Cast
	takes   []casts.NumberedTake
	numbers []casts.Number
}

func (u useCase) Execute(_ context.Context, since, until time.Time, send func([]casts.NumberedTake) error) (casts.Cast, []casts.Number, error) {
	if _, err := casts.WindowOf(since, until, now); err != nil {
		return casts.Cast{}, nil, err //nolint:wrapcheck // the fake answers as the use case does.
	}
	return u.cast, u.numbers, send(u.takes)
}

func TestTheCastAnswersNamesAndNumbersAndNoAccount(t *testing.T) {
	id, err := casts.CastIDOf("5f0c2a11-0b6d-4f7e-9a51-3f1f8f0c2a11")
	require.NoError(t, err)
	ada, err := casts.AccountIDOf("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a01")
	require.NoError(t, err)
	window := casts.Window{Since: now.Add(-12 * time.Hour), Until: now}
	inner := useCase{
		numbers: []casts.Number{1},
		cast:    casts.CastSnapshot{ID: id, MadeAt: now, Window: window, Fighters: []casts.FighterSnapshot{{Number: 1, Account: ada, Name: "Ada"}}}.Restore(),
		takes:   []casts.NumberedTake{{At: now.Add(-time.Hour), Tile: 7, Country: "fr", Previous: "de", Fighter: 1}},
	}

	answer, err := make_cast_handler.New(inner).MakeCast(t.Context(), connect.NewRequest(&clipsv1.MakeCastRequest{
		Since: timestamppb.New(window.Since),
	}))
	require.NoError(t, err)

	want := &clipsv1.Cast{
		Id: id.String(), Since: timestamppb.New(window.Since), Until: timestamppb.New(now),
		Fighters: []*clipsv1.Fighter{{Number: 1, Name: "Ada"}},
		Takes:    []*clipsv1.CastTake{{At: timestamppb.New(now.Add(-time.Hour)), TileId: 7, CountryId: "fr", PreviousCountryId: "de", Fighter: 1}},
	}
	assert.True(t, proto.Equal(want, answer.Msg.GetCast()), "%v", answer.Msg.GetCast())
	assert.NotContains(t, answer.Msg.String(), ada.String())
}

func TestAWindowTheLedgerCannotReadIsInvalidArgument(t *testing.T) {
	_, err := make_cast_handler.New(useCase{}).MakeCast(t.Context(), connect.NewRequest(&clipsv1.MakeCastRequest{}))

	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}

func TestStreamKeepsTheFinalNumbersAndAccountsOutOfTheTakeBatches(t *testing.T) {
	id, err := casts.CastIDOf("5f0c2a11-0b6d-4f7e-9a51-3f1f8f0c2a11")
	require.NoError(t, err)
	ada, err := casts.AccountIDOf("0b6d4f7e-5d7c-4a36-9a51-3f1f8f0c2a01")
	require.NoError(t, err)
	window := casts.Window{Since: now.Add(-time.Hour), Until: now}
	inner := useCase{
		cast: casts.CastSnapshot{ID: id, MadeAt: now, Window: window, Fighters: []casts.FighterSnapshot{
			{Number: 1, Name: "Eve"}, {Number: 2, Account: ada, Name: "Ada"},
		}}.Restore(),
		takes:   make([]casts.NumberedTake, 4097),
		numbers: []casts.Number{2, 1},
	}
	for i := range inner.takes {
		inner.takes[i] = casts.NumberedTake{At: window.Since, Tile: uint32(i + 1), Fighter: 2}
	}
	inner.takes[0].Fighter = 1

	const path = "/clips.v1.AdminService/StreamCast"
	handler := make_cast_handler.New(inner)
	server := httptest.NewServer(connect.NewServerStreamHandler(path, handler.StreamCast))
	t.Cleanup(server.Close)
	client := connect.NewClient[clipsv1.MakeCastRequest, clipsv1.StreamCastResponse](server.Client(), server.URL+path)
	request := &clipsv1.MakeCastRequest{Since: timestamppb.New(window.Since)}
	stream, err := client.CallServerStream(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })
	var batches []int
	var takes []*clipsv1.CastTake
	var last *clipsv1.StreamCastResponse
	for stream.Receive() {
		last = stream.Msg()
		if len(last.GetTakes()) > 0 {
			assert.Nil(t, last.GetCast())
			assert.Empty(t, last.GetFighterNumbers())
			batches = append(batches, len(last.GetTakes()))
			takes = append(takes, last.GetTakes()...)
		}
	}
	require.NoError(t, stream.Err())
	require.Equal(t, []int{4096, 1}, batches)
	require.Equal(t, []uint32{2, 1}, last.GetFighterNumbers())
	require.NotNil(t, last.GetCast())
	assert.Empty(t, last.GetCast().GetTakes())
	assert.NotContains(t, last.String(), ada.String())
	for _, take := range takes {
		take.Fighter = last.GetFighterNumbers()[take.GetFighter()-1]
	}
	last.Cast.Takes = takes
	single, err := handler.MakeCast(t.Context(), connect.NewRequest(request))
	require.NoError(t, err)
	assert.True(t, proto.Equal(single.Msg.GetCast(), last.GetCast()))
}
