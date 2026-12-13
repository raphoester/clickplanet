package usecases_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/raphoester/clickplanet.lol-backend/internal/lobbies/internal/lobby"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

var errAway = errors.New("the other module did not answer")

type planetLock struct {
	account lobby.AccountID
	tiles   []lobby.TileID
	freed   bool
}

// planet holds tiles on one board, locks and moves them as the planet module does: each call idempotent by its id.
type planet struct {
	mu        sync.Mutex
	board     string
	holders   map[lobby.TileID]lobby.AccountID
	countries map[lobby.TileID]lobby.Country
	locks     map[lobby.LockID]*planetLock
	freed     *cpcolls.Set[lobby.LockID]
	moved     *cpcolls.Set[lobby.ID]
	// The next calls of each kind fail with no answer; lostLock makes the lock, then loses its answer.
	failLock, failUnlock, failTransfer, lostLock int
	// A tile of this account's next lock is taken by someone else between the pick and the lock.
	stealFrom lobby.AccountID
	// The map takes no lock: an arena plays, or a reset runs.
	busy bool
}

// tiles is the board's size: a tile past it is on no board.
const tiles = 100_000

func newPlanet() *planet {
	return &planet{
		board: "earth-2", holders: map[lobby.TileID]lobby.AccountID{}, countries: map[lobby.TileID]lobby.Country{},
		locks: map[lobby.LockID]*planetLock{}, freed: cpcolls.NewSet[lobby.LockID](), moved: cpcolls.NewSet[lobby.ID](),
	}
}

func (p *planet) give(account lobby.AccountID, country lobby.Country, tiles ...lobby.TileID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, tile := range tiles {
		p.holders[tile], p.countries[tile] = account, country
	}
}

func (p *planet) heldBy(account lobby.AccountID) []lobby.TileID {
	p.mu.Lock()
	defer p.mu.Unlock()
	var tiles []lobby.TileID
	for tile, holder := range p.holders {
		if holder == account {
			tiles = append(tiles, tile)
		}
	}
	slices.Sort(tiles)
	return tiles
}

func (p *planet) countryOf(tile lobby.TileID) lobby.Country {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.countries[tile]
}

// held are the locks planet still holds.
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

// reset is a season's reset: every lock freed.
func (p *planet) reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, held := range p.locks {
		held.freed = true
	}
}

func (p *planet) lockedLocked(tile lobby.TileID) bool {
	for _, held := range p.locks {
		if !held.freed && slices.Contains(held.tiles, tile) {
			return true
		}
	}
	return false
}

func (p *planet) HeldNear(_ context.Context, account lobby.AccountID, epicentre lobby.TileID) (string, []lobby.TileID, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var tiles []lobby.TileID
	for tile, holder := range p.holders {
		if holder == account && !p.lockedLocked(tile) {
			tiles = append(tiles, tile)
		}
	}
	slices.SortFunc(tiles, func(a, b lobby.TileID) int {
		return cmp.Or(cmp.Compare(distance(a, epicentre), distance(b, epicentre)), cmp.Compare(a, b))
	})
	return p.board, tiles, nil
}

func distance(a, b lobby.TileID) int64 {
	d := int64(a) - int64(b)
	if d < 0 {
		return -d
	}
	return d
}

func (p *planet) Lock(_ context.Context, board string, held lobby.BetLock) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failLock > 0 {
		p.failLock--
		return errAway
	}
	if p.busy {
		return fmt.Errorf("%w: the map takes no lock", lobby.ErrPlanetRefused)
	}
	if held.Account == p.stealFrom {
		p.stealFrom = lobby.AccountID{}
		p.holders[held.Tiles[0]], p.countries[held.Tiles[0]] = eve, "it"
		return fmt.Errorf("%w: tile %d was taken", lobby.ErrPlanetRefused, held.Tiles[0])
	}
	if found, ok := p.locks[held.Lock]; ok {
		if found.freed {
			return fmt.Errorf("%w: lock %s was freed", lobby.ErrPlanetRefused, held.Lock)
		}
		return nil
	}
	if p.freed.Contains(held.Lock) || board != p.board {
		return fmt.Errorf("%w: lock %s", lobby.ErrPlanetRefused, held.Lock)
	}
	for _, tile := range held.Tiles {
		if p.holders[tile] != held.Account || p.lockedLocked(tile) {
			return fmt.Errorf("%w: tile %d", lobby.ErrPlanetRefused, tile)
		}
	}
	p.locks[held.Lock] = &planetLock{account: held.Account, tiles: slices.Clone(held.Tiles)}
	if p.lostLock > 0 {
		p.lostLock--
		return errAway
	}
	return nil
}

func (p *planet) Unlock(_ context.Context, lock lobby.LockID) error {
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
	_ context.Context, id lobby.ID, board string, locks []lobby.LockID, awards []lobby.Award, country lobby.Country,
) error {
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
		return fmt.Errorf("%w: board %s", lobby.ErrPlanetRefused, board)
	}
	for _, lock := range locks {
		if found, ok := p.locks[lock]; !ok || found.freed {
			return fmt.Errorf("%w: lock %s", lobby.ErrPlanetRefused, lock)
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

func (p *planet) Positions(_ context.Context, asked []lobby.TileID) (string, lobby.Positions, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, tile := range asked {
		if tile >= tiles {
			return "", nil, fmt.Errorf("%w: tile %d is past the board", lobby.ErrPlanetRefused, tile)
		}
	}
	return p.board, equator{}, nil
}

type equator struct{}

func (equator) Position(tile lobby.TileID) (lobby.Vec3, bool) {
	angle := float64(tile) * 0.001
	return lobby.Vec3{X: math.Cos(angle), Y: math.Sin(angle)}, true
}

// matches plays a lobby's battle in memory, as the minigames module does: a restart forgets them.
type matches struct {
	mu       sync.Mutex
	booked   map[lobby.ID][]lobby.Team
	rankings map[lobby.ID][]lobby.Country
	refuse   bool
}

func newMatches() *matches {
	return &matches{booked: map[lobby.ID][]lobby.Team{}, rankings: map[lobby.ID][]lobby.Country{}}
}

func (m *matches) Play(_ context.Context, id lobby.ID, _ string, _ uint32, teams []lobby.Team) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.refuse {
		return fmt.Errorf("%w: a player plays another match", lobby.ErrMatchRefused)
	}
	m.booked[id] = teams
	return nil
}

func (m *matches) Ranking(_ context.Context, id lobby.ID) ([]lobby.Country, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.booked[id]; !ok {
		return nil, false, fmt.Errorf("%w: %s", lobby.ErrMatchLost, id)
	}
	ranking, ended := m.rankings[id]
	return ranking, ended, nil
}

func (m *matches) teams(id lobby.ID) ([]lobby.Team, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	teams, ok := m.booked[id]
	return teams, ok
}

func (m *matches) end(id lobby.ID, ranking ...lobby.Country) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rankings[id] = ranking
}

func (m *matches) forget() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.booked = map[lobby.ID][]lobby.Team{}
}

type levels map[lobby.AccountID]uint32

func (l levels) LevelOf(_ context.Context, account lobby.AccountID) (uint32, error) {
	return l[account], nil
}

type allegiances map[lobby.AccountID]lobby.Country

func (a allegiances) CountryOf(_ context.Context, account lobby.AccountID) (lobby.Country, error) {
	return a[account], nil
}

// regions: province 173 is 400 tiles; the organiser holds what the map says.
type regions map[lobby.AccountID]uint32

func (r regions) RegionOf(_ context.Context, organiser lobby.AccountID, province uint32) (lobby.Region, error) {
	if province != 173 {
		return lobby.Region{}, fmt.Errorf("%w: province %d", lobby.ErrRegion, province)
	}
	return lobby.Region{Board: "earth-2", Province: 173, Tiles: 400, Held: r[organiser], Centre: 1000}, nil
}
