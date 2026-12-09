package matches

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/countryclicker-backend/internal/matches/internal/ground"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/observer"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_keep"
	"github.com/raphoester/countryclicker-backend/internal/matches/internal/rooms/prom_rooms"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpconnect"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpprom"
	"github.com/raphoester/countryclicker-backend/internal/shared/cpratelimit"
	"github.com/raphoester/countryclicker-backend/internal/shared/cptime"
)

func TestEverySeriesOfTheModuleFitsOneRegistry(t *testing.T) {
	registry := cpprom.NewRegistry()
	logger := slog.New(slog.DiscardHandler)

	require.NotPanics(t, func() {
		kept := prom_keep.New(rooms.NewMemoryStore(), registry)
		all := rooms.New([]*ground.Ground{}, 1, time.Now, milestones{}, observer.New(logger, registry), kept)
		observer.CountRooms(all, registry)
		prom_rooms.New(all, registry)
		for _, name := range []string{"guests", "rooms", "clicks", "chat_messages", "chat_reports", "chat_history"} {
			limiter := cpratelimit.New(name, cpratelimit.Config{PerSecond: 1, Burst: 1}, cptime.SystemClock{})
			cpconnect.CountRefusals(limiter, name, registry)
		}
	})

	families, err := registry.Gather()
	require.NoError(t, err)
	names := make([]string, 0, len(families))
	for _, family := range families {
		names = append(names, family.GetName())
	}
	assert.Subset(t, names, []string{"rooms", "room_listeners", "rate_limit_refusals_total"})
}
