package get_source_funnel_handler_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	shopv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/shop/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/orders"
	"github.com/raphoester/clickplanet.lol-backend/internal/shop/internal/shopv1controller/get_source_funnel_handler"
)

// query answers a funnel of zeros per source asked, and keeps what it was asked.
type query struct{ asked [][]orders.Source }

func (q *query) Funnel(_ context.Context, sources []orders.Source) (*shopv1.GetSourceFunnelResponse, error) {
	q.asked = append(q.asked, sources)
	answer := &shopv1.GetSourceFunnelResponse{}
	for _, source := range sources {
		answer.Funnels = append(answer.Funnels, &shopv1.SourceFunnel{Source: source.String()})
	}
	return answer, nil
}

func ask(t *testing.T, q *query, sources ...string) (*connect.Response[shopv1.GetSourceFunnelResponse], error) {
	t.Helper()
	return get_source_funnel_handler.New(q).GetSourceFunnel(t.Context(), //nolint:wrapcheck // the test reads the handler's own error.
		connect.NewRequest(&shopv1.GetSourceFunnelRequest{Sources: sources}))
}

func TestEachSourceIsAskedOnceInTheOrderFirstAsked(t *testing.T) {
	q := &query{}

	answer, err := ask(t, q, "mail:b", "mail:a", "mail:b")
	require.NoError(t, err)

	assert.Equal(t, [][]orders.Source{{"mail:b", "mail:a"}}, q.asked)
	require.Len(t, answer.Msg.GetFunnels(), 2)
}

func TestNoSourceAskedReadsNothing(t *testing.T) {
	q := &query{}

	answer, err := ask(t, q)
	require.NoError(t, err)

	assert.Empty(t, answer.Msg.GetFunnels())
	assert.Empty(t, q.asked)
}

func TestASourceOfAnotherShapeOrTooManyAreRefused(t *testing.T) {
	for name, sources := range map[string][]string{
		"a space":  {"mail:a", "mail a"},
		"empty":    {""},
		"too long": {strings.Repeat("a", 65)},
		"too many": make([]string, get_source_funnel_handler.MaxSources+1),
	} {
		q := &query{}

		_, err := ask(t, q, sources...)

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err), name)
		assert.Empty(t, q.asked, name)
	}
}
