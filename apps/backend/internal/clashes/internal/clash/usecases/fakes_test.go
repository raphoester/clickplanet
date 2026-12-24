package usecases_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/clashes/internal/clash"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var errAway = errors.New("the other module did not answer")

type presenceFunc func(context.Context, clash.AccountID) (time.Time, error)

func (f presenceFunc) LastSeenAt(ctx context.Context, account clash.AccountID) (time.Time, error) {
	return f(ctx, account)
}

type planetLock struct {
	account clash.AccountID
	tiles   []clash.TileID
	freed   bool
}

type planet struct {
	mu                                           sync.Mutex
	board                                        string
	holders                                      map[clash.TileID]clash.AccountID
	countries                                    map[clash.TileID]clash.Country
	locks                                        map[clash.LockID]*planetLock
	freed                                        *cpcolls.Set[clash.LockID]
	moved                                        *cpcolls.Set[clash.ID]
	failLock, failUnlock, failTransfer, lostLock int
	hangLock, hangTransfer                       int
	stealFrom                                    clash.AccountID
	busy                                         bool
	closed                                       clash.Country
	forbidden                                    testing.TB
}

const tiles = 100_000

func newPlanet() *planet {
	return &planet{
		board: "earth-2", holders: map[clash.TileID]clash.AccountID{}, countries: map[clash.TileID]clash.Country{},
		locks: map[clash.LockID]*planetLock{}, freed: cpcolls.NewSet[clash.LockID](), moved: cpcolls.NewSet[clash.ID](),
	}
}

func (p *planet) give(account clash.AccountID, country clash.Country, tiles ...clash.TileID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, tile := range tiles {
		p.holders[tile], p.countries[tile] = account, country
	}
}

func (p *planet) heldBy(account clash.AccountID) []clash.TileID {
	p.mu.Lock()
	defer p.mu.Unlock()
	var tiles []clash.TileID
	for tile, holder := range p.holders {
		if holder == account {
			tiles = append(tiles, tile)
		}
	}
	slices.Sort(tiles)
	return tiles
}

func (p *planet) countryOf(tile clash.TileID) clash.Country {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.countries[tile]
}

func (p *planet) held() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for _, held := range p.locks {
		if !held.freed {
			count++
		}
	}
	return count
}

func (p *planet) reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, held := range p.locks {
		held.freed = true
	}
}

func (p *planet) lockedLocked(tile clash.TileID) bool {
	for _, held := range p.locks {
		if !held.freed && slices.Contains(held.tiles, tile) {
			return true
		}
	}
	return false
}

func (p *planet) HeldNear(_ context.Context, account clash.AccountID, country clash.Country, epicentre clash.TileID) (string, []clash.TileID, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var tiles []clash.TileID
	for tile, holder := range p.holders {
		if holder == account && p.countries[tile] == country && !p.lockedLocked(tile) {
			tiles = append(tiles, tile)
		}
	}
	slices.SortFunc(tiles, func(a, b clash.TileID) int {
		return cmp.Or(cmp.Compare(distance(a, epicentre), distance(b, epicentre)), cmp.Compare(a, b))
	})
	return p.board, tiles, nil
}

func distance(a, b clash.TileID) int64 {
	d := int64(a) - int64(b)
	if d < 0 {
		return -d
	}
	return d
}

func (p *planet) hangs(ctx context.Context, next *int) error {
	p.mu.Lock()
	hang := *next > 0
	if hang {
		*next--
	}
	p.mu.Unlock()
	if !hang {
		return nil
	}
	<-ctx.Done()
	return fmt.Errorf("%w: the call hung", ctx.Err())
}

func (p *planet) Lock(ctx context.Context, board string, country clash.Country, held clash.BetLock) error {
	p.forbid("LockTiles")
	if err := p.hangs(ctx, &p.hangLock); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failLock > 0 {
		p.failLock--
		return errAway
	}
	if p.busy {
		return fmt.Errorf("%w: the map takes no lock", clash.ErrPlanetRefused)
	}
	if held.Account == p.stealFrom {
		p.stealFrom = clash.AccountID{}
		p.holders[held.Tiles[0]], p.countries[held.Tiles[0]] = eve, "it"
		return fmt.Errorf("%w: tile %d was taken", clash.ErrPlanetRefused, held.Tiles[0])
	}
	if found, ok := p.locks[held.Lock]; ok {
		if found.freed {
			return fmt.Errorf("%w: lock %s was freed", clash.ErrPlanetRefused, held.Lock)
		}
		return nil
	}
	if p.freed.Contains(held.Lock) || board != p.board {
		return fmt.Errorf("%w: lock %s", clash.ErrPlanetRefused, held.Lock)
	}
	for _, tile := range held.Tiles {
		if p.holders[tile] != held.Account || p.countries[tile] != country || p.lockedLocked(tile) {
			return fmt.Errorf("%w: tile %d", clash.ErrPlanetRefused, tile)
		}
	}
	p.locks[held.Lock] = &planetLock{account: held.Account, tiles: slices.Clone(held.Tiles)}
	if p.lostLock > 0 {
		p.lostLock--
		return errAway
	}
	return nil
}

func (p *planet) Unlock(_ context.Context, lock clash.LockID) error {
	p.forbid("UnlockTiles")
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failUnlock > 0 {
		p.failUnlock--
		return errAway
	}
	if found, ok := p.locks[lock]; ok {
		found.freed = true
		return nil
	}
	p.freed.Add(lock)
	return nil
}

func (p *planet) Transfer(
	ctx context.Context, id clash.ID, board string, locks []clash.LockID, awards []clash.Award, country clash.Country,
) error {
	p.forbid("TransferTiles")
	if err := p.hangs(ctx, &p.hangTransfer); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failTransfer > 0 {
		p.failTransfer--
		return errAway
	}
	if p.moved.Contains(id) {
		return nil
	}
	if board != p.board {
		return fmt.Errorf("%w: board %s", clash.ErrPlanetRefused, board)
	}
	if country == p.closed {
		return fmt.Errorf("%w: flag %s is closed", clash.ErrPlanetRefused, country)
	}
	for _, lock := range locks {
		if found, ok := p.locks[lock]; !ok || found.freed {
			return fmt.Errorf("%w: lock %s", clash.ErrPlanetRefused, lock)
		}
	}
	for _, award := range awards {
		for _, tile := range award.Tiles {
			p.holders[tile], p.countries[tile] = award.Account, country
		}
	}
	for _, lock := range locks {
		p.locks[lock].freed = true
	}
	p.moved.Add(id)
	return nil
}

func (p *planet) forbid(call string) {
	if p.forbidden != nil {
		p.forbidden.Errorf("planet's %s was called during a test clash", call)
	}
}

func (p *planet) Positions(_ context.Context, asked []clash.TileID) (string, clash.Positions, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, tile := range asked {
		if tile >= tiles {
			return "", nil, fmt.Errorf("%w: tile %d is past the board", clash.ErrPlanetRefused, tile)
		}
	}
	return p.board, equator{}, nil
}

type equator struct{}

func (equator) Position(tile clash.TileID) (clash.Vec3, bool) {
	angle := float64(tile) * 0.001
	return clash.Vec3{X: math.Cos(angle), Y: math.Sin(angle)}, true
}

type matches struct {
	mu       sync.Mutex
	booked   map[clash.ID][]clash.Team
	games    map[clash.ID]clash.Game
	rankings map[clash.ID][]clash.Country
	stopped  *cpcolls.Set[clash.ID]
	refuse   bool
	failStop int
}

func newMatches() *matches {
	return &matches{
		booked: map[clash.ID][]clash.Team{}, games: map[clash.ID]clash.Game{}, rankings: map[clash.ID][]clash.Country{}, stopped: cpcolls.NewSet[clash.ID](),
	}
}

func (m *matches) Stop(_ context.Context, id clash.ID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failStop > 0 {
		m.failStop--
		return errAway
	}
	if _, ok := m.booked[id]; ok {
		m.stopped.Add(id)
	}
	delete(m.booked, id)
	return nil
}

func (m *matches) wasStopped(id clash.ID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped.Contains(id)
}

func (m *matches) Play(_ context.Context, id clash.ID, game clash.Game, _ string, _ uint32, teams []clash.Team) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.refuse {
		return fmt.Errorf("%w: a player plays another match", clash.ErrMatchRefused)
	}
	m.booked[id], m.games[id] = teams, game
	return nil
}

func (m *matches) Ranking(_ context.Context, id clash.ID) ([]clash.Country, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.booked[id]; !ok {
		return nil, false, fmt.Errorf("%w: %s", clash.ErrMatchLost, id)
	}
	ranking, ended := m.rankings[id]
	return ranking, ended, nil
}

func (m *matches) teams(id clash.ID) ([]clash.Team, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	teams, ok := m.booked[id]
	return teams, ok
}

func (m *matches) game(id clash.ID) clash.Game {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.games[id]
}

func (m *matches) end(id clash.ID, ranking ...clash.Country) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rankings[id] = ranking
}

func (m *matches) forget() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.booked = map[clash.ID][]clash.Team{}
}

type levels map[clash.AccountID]uint32

func (l levels) LevelOf(_ context.Context, account clash.AccountID) (uint32, error) {
	return l[account], nil
}

type allegiances map[clash.AccountID]clash.Country

func (a allegiances) CountryOf(_ context.Context, account clash.AccountID) (clash.Country, error) {
	return a[account], nil
}

type regions map[clash.AccountID]uint32

func (r regions) RegionOf(_ context.Context, organiser clash.AccountID, country clash.Country, province uint32) (clash.Region, error) {
	if province != 173 {
		return clash.Region{}, fmt.Errorf("%w: province %d", clash.ErrRegion, province)
	}
	return clash.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: r[organiser], Centre: 1000}, nil
}
