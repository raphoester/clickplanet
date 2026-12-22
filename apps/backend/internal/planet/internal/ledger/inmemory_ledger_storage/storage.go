package inmemory_ledger_storage

import (
	"log/slog"
	"maps"
	"math"
	"sync"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/clicks"
	"github.com/raphoester/clickplanet.lol-backend/internal/planet/internal/ledger"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

type Config struct {
	FlushInterval time.Duration
	MaxTakes      int
}

const (
	defaultFlushInterval = time.Second
	defaultMaxTakes      = 4_000_000

	chunkSize = 1 << 16
)

func (c Config) withDefaults() Config {
	if c.FlushInterval <= 0 {
		c.FlushInterval = defaultFlushInterval
	}
	if c.MaxTakes <= 0 {
		c.MaxTakes = defaultMaxTakes
	}
	return c
}

func New(config Config, persistence Persistence, logger *slog.Logger) *Storage {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	return &Storage{
		config:      config.withDefaults(),
		persistence: persistence,
		logger:      logger,
		forgotten:   make(map[ledger.Caller]ledger.Span),
		savedMarks:  make(savedMarks),
		dirtyMarks:  cpcolls.NewSet[ledger.Caller](),
	}
}

// A record is never changed or reused once written: Replay reads them outside the lock.
type Storage struct {
	config      Config
	persistence Persistence
	logger      *slog.Logger

	mu        sync.Mutex
	chunks    []*chunk
	head      int
	next      ledger.Position
	forgotten map[ledger.Caller]ledger.Span
	full      bool

	flushMu    sync.Mutex
	saved      ledger.Position
	savedHead  ledger.Position
	savedMarks savedMarks
	dirtyMarks *cpcolls.Set[ledger.Caller]
}

var _ ledger.Storage = (*Storage)(nil)

type record struct {
	at        uint32
	tile      uint32
	scope     uint32
	account   uint32
	country   uint16
	previous  uint16
	kind      uint8
	stage     uint8
	forgotten bool
}

type chunk struct {
	first     ledger.Position
	records   []record
	callers   []string
	countries []string
	kinds     []string
	stages    []clicks.Stage
	payloads  []payload
	transfers []transfer
	precise   []savedTime

	callerIDs  map[string]uint32
	countryIDs map[string]uint16
	kindIDs    map[string]uint8
	stageIDs   map[clicks.Stage]uint8
}

type payload struct {
	position ledger.Position
	bytes    []byte
}

func newChunk(first ledger.Position) *chunk {
	return &chunk{
		first:      first,
		records:    make([]record, 0, chunkSize),
		callerIDs:  make(map[string]uint32),
		countryIDs: make(map[string]uint16),
		kindIDs:    make(map[string]uint8),
		stageIDs:   make(map[clicks.Stage]uint8),
	}
}

func (c *chunk) internCountry(value string) (uint16, bool) {
	if id, ok := c.countryIDs[value]; ok {
		return id, true
	}
	if len(c.countries) > math.MaxUint16 {
		return 0, false
	}

	id := uint16(len(c.countries))
	c.countryIDs[value] = id
	c.countries = append(c.countries, value)

	return id, true
}

func (c *chunk) internKind(value string) (uint8, bool) {
	if id, ok := c.kindIDs[value]; ok {
		return id, true
	}
	if len(c.kinds) > math.MaxUint8 {
		return 0, false
	}

	id := uint8(len(c.kinds))
	c.kindIDs[value] = id
	c.kinds = append(c.kinds, value)

	return id, true
}

func (c *chunk) internStage(value clicks.Stage) (uint8, bool) {
	if id, ok := c.stageIDs[value]; ok {
		return id, true
	}
	if len(c.stages) > math.MaxUint8 {
		return 0, false
	}

	id := uint8(len(c.stages))
	c.stageIDs[value] = id
	c.stages = append(c.stages, value)

	return id, true
}

func (c *chunk) internCaller(value string) uint32 {
	id, ok := c.callerIDs[value]
	if !ok {
		id = uint32(len(c.callers)) //nolint:gosec // at most two per record.
		c.callerIDs[value] = id
		c.callers = append(c.callers, value)
	}

	return id
}

func (s *Storage) Append(on clicks.Stage, event ledger.Event) {
	entry, err := event.Entry()
	if err != nil {
		s.logger.Error("the ledger cannot write an event down, so it is not kept", slog.Any("error", err))
		return
	}
	entry.Stage = on
	net := transferOf(event)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.appendLocked(entry, net)
}

func (s *Storage) appendLocked(entry ledger.Entry, net map[string]int64) {
	open := s.openChunkLocked()

	country, fits := open.internCountry(entry.Country)
	previous, fitsToo := open.internCountry(entry.Previous)
	kind, fitsAlso := open.internKind(entry.Kind)
	stage, fitsEven := open.internStage(entry.Stage)
	if !fits || !fitsToo || !fitsAlso || !fitsEven {
		s.sealLocked(open)
		open = s.openChunkLocked()
		country, _ = open.internCountry(entry.Country)
		previous, _ = open.internCountry(entry.Previous)
		kind, _ = open.internKind(entry.Kind)
		stage, _ = open.internStage(entry.Stage)
	}

	if entry.Payload != nil {
		open.payloads = append(open.payloads, payload{position: s.next, bytes: entry.Payload})
	}
	if len(net) != 0 && entry.Stage.Map == clicks.World {
		open.transfers = append(open.transfers, transfer{Stored: Stored{Position: s.next, Entry: entry}, net: net})
	}
	open.records = append(open.records, record{
		at:        seconds(entry.At),
		tile:      entry.Tile,
		scope:     open.internCaller(entry.Scope),
		account:   open.internCaller(entry.Account),
		country:   country,
		previous:  previous,
		kind:      kind,
		stage:     stage,
		forgotten: entry.Forgotten,
	})
	s.next++

	if excess := s.liveLocked() - s.config.MaxTakes; excess > 0 {
		s.dropLocked(excess)
		if !s.full {
			s.full = true
			s.logger.Warn("the ledger is full, dropping its oldest takes before the retention does",
				slog.Int("maxTakes", s.config.MaxTakes))
		}
	}
}

func (s *Storage) openChunkLocked() *chunk {
	if n := len(s.chunks); n > 0 {
		if last := s.chunks[n-1]; last.callerIDs != nil && len(last.records) < chunkSize {
			return last
		}
		s.sealLocked(s.chunks[n-1])
	}

	open := newChunk(s.next)
	s.chunks = append(s.chunks, open)

	return open
}

func (s *Storage) sealLocked(c *chunk) {
	c.callerIDs = nil
	c.countryIDs = nil
	c.kindIDs = nil
	c.stageIDs = nil
}

func (s *Storage) liveLocked() int {
	return int(s.next - s.headPositionLocked()) //nolint:gosec // bounded by MaxTakes.
}

func (s *Storage) headPositionLocked() ledger.Position {
	if len(s.chunks) == 0 {
		return s.next
	}

	return s.chunks[0].first + ledger.Position(s.head) //nolint:gosec // head < chunkSize.
}

func (s *Storage) dropLocked(n int) {
	for n > 0 && len(s.chunks) > 0 {
		first := s.chunks[0]
		step := min(n, len(first.records)-s.head)
		s.head += step
		n -= step

		if s.head < len(first.records) {
			break
		}
		s.chunks[0] = nil
		s.chunks = s.chunks[1:]
		s.head = 0
	}

	s.forgetMarksLocked()
}

func (s *Storage) forgetMarksLocked() {
	head := s.headPositionLocked()
	s.savedMarks.dropBefore(head)
	for caller, read := range s.forgotten {
		if read.Before <= head {
			delete(s.forgotten, caller)
		}
	}
}

func (s *Storage) ForgetBefore(cutoff time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	defer func() { s.full = s.liveLocked() >= s.config.MaxTakes }()

	limit := seconds(cutoff)
	n := 0
	for _, c := range s.chunks {
		start := 0
		if c == s.chunks[0] {
			start = s.head
		}

		for _, r := range c.records[start:] {
			if r.at >= limit {
				s.dropLocked(n)
				return
			}
			n++
		}
	}

	s.dropLocked(n)
}

func (s *Storage) Forget(caller ledger.Caller, read ledger.Span) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if read.Before > s.forgotten[caller].Before && read.Before > s.headPositionLocked() {
		s.forgotten[caller] = read
		s.dirtyMarks.Add(caller)
	}
}

type view struct {
	first     ledger.Position
	records   []record
	callers   []string
	countries []string
	kinds     []string
	stages    []clicks.Stage
	payloads  []payload
	precise   []savedTime
}

func (s *Storage) viewsLocked(from ledger.Position) []view {
	views := make([]view, 0, len(s.chunks))
	for i, c := range s.chunks {
		start := 0
		if i == 0 {
			start = s.head
		}
		if end := c.first + ledger.Position(len(c.records)); end <= from { //nolint:gosec // at most chunkSize.
			continue
		}
		if from > c.first+ledger.Position(start) { //nolint:gosec // at most chunkSize.
			start = int(from - c.first) //nolint:gosec // inside this chunk.
		}

		first := c.first + ledger.Position(start) //nolint:gosec // at most chunkSize.
		payloads := c.payloads[:len(c.payloads):len(c.payloads)]
		for len(payloads) > 0 && payloads[0].position < first {
			payloads = payloads[1:]
		}

		views = append(views, view{
			first:     first,
			records:   c.records[start:len(c.records):len(c.records)],
			callers:   c.callers[:len(c.callers):len(c.callers)],
			countries: c.countries[:len(c.countries):len(c.countries)],
			kinds:     c.kinds[:len(c.kinds):len(c.kinds)],
			stages:    c.stages[:len(c.stages):len(c.stages)],
			payloads:  payloads,
			precise:   c.precise[:len(c.precise):len(c.precise)],
		})
	}

	return views
}

func (s *Storage) Replay(see func(on clicks.Stage, event ledger.Event)) ledger.Position {
	end, _ := s.ReplayThrough(func(ledger.Position) (*ledger.Erasure, error) { return ledger.NewErasure(), nil }, func(on clicks.Stage, event ledger.Event) error {
		see(on, event)
		return nil
	})
	return end
}

// ReplayThrough reads the events from the head on through erased(head): the erasure of every event before the head.
func (s *Storage) ReplayThrough(
	erased func(head ledger.Position) (*ledger.Erasure, error), see func(on clicks.Stage, event ledger.Event) error,
) (ledger.Position, error) {
	s.mu.Lock()
	head := s.headPositionLocked()
	views := s.viewsLocked(head)
	end := s.next
	forgotten := maps.Clone(s.forgotten)
	s.mu.Unlock()

	erasure, err := erased(head)
	if err != nil {
		return 0, err
	}
	for _, v := range views {
		payloads := v.payloads
		for i := range v.records {
			var stored Stored
			stored, payloads = v.stored(i, payloads)
			stored.Entry.Forgotten = forgottenAt(forgotten, stored.Entry, stored.Position)

			event, kept, err := erasure.Read(stored.Entry)
			if err != nil {
				s.logger.Error("an event of the ledger does not read back, so it is not replayed",
					slog.Uint64("position", uint64(stored.Position)), slog.Any("error", err))
				continue
			}
			if kept {
				if err := see(stored.Entry.Stage, event); err != nil {
					return 0, err
				}
			}
		}
	}

	return end, nil
}

// ReplayEntries reads every entry from the head on as it is kept: a forgotten one too, and none read as an event.
func (s *Storage) ReplayEntries(see func(ledger.Entry)) {
	s.mu.Lock()
	views := s.viewsLocked(s.headPositionLocked())
	forgotten := maps.Clone(s.forgotten)
	s.mu.Unlock()

	for _, v := range views {
		payloads := v.payloads
		for i := range v.records {
			var stored Stored
			stored, payloads = v.stored(i, payloads)
			stored.Entry.Forgotten = forgottenAt(forgotten, stored.Entry, stored.Position)
			see(stored.Entry)
		}
	}
}

// Only what postgres holds, so a take a hard kill loses is never told; answers the position to read from next.
func (s *Storage) ReplaySaved(
	from ledger.Position, most int, see func(ledger.Position, clicks.Stage, ledger.Event),
) ledger.Position {
	s.mu.Lock()
	from = max(from, s.headPositionLocked())
	end := min(s.saved, from+ledger.Position(most)) //nolint:gosec // most is a batch size.
	views := s.viewsLocked(from)
	s.mu.Unlock()

	for _, v := range views {
		payloads := v.payloads
		for i := range v.records {
			var stored Stored
			stored, payloads = v.stored(i, payloads)
			if stored.Position >= end {
				return end
			}

			event, err := ledger.EventOf(stored.Entry)
			if err != nil {
				s.logger.Error("an event of the ledger does not read back, so it is not told",
					slog.Uint64("position", uint64(stored.Position)), slog.Any("error", err))
				continue
			}
			see(stored.Position, stored.Entry.Stage, event)
		}
	}

	return max(from, end)
}

func forgottenAt(forgotten map[ledger.Caller]ledger.Span, entry ledger.Entry, position ledger.Position) bool {
	if forgotten[ledger.Caller{Scope: entry.Scope}].Holds(position) {
		return true
	}

	return entry.Account != "" && forgotten[ledger.Caller{Account: entry.Account}].Holds(position)
}

func (v view) stored(i int, payloads []payload) (Stored, []payload) {
	r := v.records[i]
	position := v.first + ledger.Position(i) //nolint:gosec // i < chunkSize.

	entry := ledger.Entry{
		Stage:    v.stages[r.stage],
		Kind:     v.kinds[r.kind],
		Tile:     r.tile,
		Scope:    v.callers[r.scope],
		Account:  v.callers[r.account],
		Country:  v.countries[r.country],
		Previous: v.countries[r.previous],
		At:       time.Unix(int64(r.at), 0).UTC(),
	}
	if len(payloads) > 0 && payloads[0].position == position {
		entry.Payload, payloads = payloads[0].bytes, payloads[1:]
	}

	return Stored{Position: position, Entry: entry}, payloads
}

func seconds(at time.Time) uint32 {
	return uint32(min(max(at.Unix(), 0), math.MaxUint32)) //nolint:gosec // clamped.
}
