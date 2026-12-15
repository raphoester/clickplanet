package planes

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

const (
	BombFall      = 0.5
	BombThrow     = 0.3
	planeRadius   = 1.27
	maxHP         = 100
	regenPerSec   = 7
	gunRange      = 10.7
	gunCone       = 0.42
	bulletSpeed   = 41
	bulletLife    = 0.32
	bulletHoming  = 5.5
	AARange       = 7.3
	boundsMargin  = 6
	safeComeback  = 18
	LoopSeconds   = 0.8
	loopUpFrom    = 0.1
	loopUpTo      = 0.9
	PadRadius     = 1.8
	Boost         = 1.6
	BoostSeconds  = 2.5
	padSpent      = 6
	history       = 160
	Tick          = 1.0 / 30
	TickSteps     = 4
	maxUnlag      = 0.5
	gunGap        = 0.065
	gunDamage     = 4.8
	flakEvery     = 0.6
	flakFlight    = 0.5
	flakMiss      = 0.5
	flakBurst     = 3
	flakDamage    = 40
	flakMean      = 0.5
	flakWindow    = 0.6
	comebackTries = 40
)

type Plane struct {
	ID          int
	Faction     int
	Clock       float64
	Cmd         uint32
	X           float64
	Y           float64
	Heading     float64
	Want        float64
	HP          float64
	Alive       bool
	RespawnAt   float64
	ShieldUntil float64
	GunAt       float64
	Bombs       int
	Reload      float64
	Kills       int
	Deaths      int
	BombAt      float64
	Turn        float64
	Repairing   bool
	ComebackX   float64
	ComebackY   float64
	DownAt      float64
	LoopAt      float64
	LoopFrom    float64
	LoopTo      float64
	LoopReadyAt float64
	BoostUntil  float64
	PadReady    []float64
}

type Pad struct{ X, Y float64 }

type Fort struct {
	Tile    int
	X, Y    float64
	Capital bool
	Home    int
	nextAt  float64
}

type bullet struct {
	x, y, vx, vy, until float64
	faction, owner      int
	target              int
	cmd                 uint32
}

type bomb struct {
	x0, y0, x, y, at, lands float64
	faction, owner          int
	cmd                     uint32
}

type shell struct {
	x0, y0, x, y, at, bursts float64
	faction, target          int
}

type Command struct {
	Seq    uint32
	Steers []float64
	Loop   bool
	Bombs  int
	View   float64
}

type Dogfight struct {
	ground  *Ground
	rules   Rules
	random  *rand.Rand
	planes  []*Plane
	bullets []bullet
	bombs   []bomb
	shells  []shell
	forts   []Fort
	pads    []Pad
	owner   []uint8
	held    []int
	time    float64
	track   []float64
	trackAt int
	frozen  *cpcolls.Set[int]
	lagOf   []float64
	events  []Event
	scratch []int
}

func NewDogfight(ground *Ground, teams int, factions []int, rules Rules, seed uint64) *Dogfight {
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // a game's dice, not a secret.
	owner, capitals := ground.split(teams, random)
	b := &Dogfight{
		ground: ground, rules: rules, random: random, owner: owner, held: make([]int, teams+1),
		track: make([]float64, len(factions)*history*5), frozen: cpcolls.NewSet[int](), lagOf: make([]float64, len(factions)),
	}
	for _, o := range owner {
		b.held[o]++
	}
	b.forts = fortsOf(ground, owner, capitals, max(1, rules.Forts), random)
	if rules.Pads {
		b.pads = padsOf(ground, teams)
	}
	for k, faction := range factions {
		p := &Plane{
			ID: k, Faction: faction, HP: 0, BombAt: -10, DownAt: -10, LoopAt: -10, BoostUntil: -10,
			PadReady: make([]float64, len(b.pads)),
		}
		b.planes = append(b.planes, p)
		p.Bombs = rules.Bombs
		b.placeComeback(p, true)
		b.spawn(p, true)
	}
	return b
}

func (b *Dogfight) Time() float64 { return b.time }

func (b *Dogfight) Rules() Rules { return b.rules }

func (b *Dogfight) Planes() []Plane {
	out := make([]Plane, len(b.planes))
	for k, p := range b.planes {
		out[k] = *p
		out[k].PadReady = slices.Clone(p.PadReady)
	}
	return out
}

func (b *Dogfight) Owners() []uint8 { return slices.Clone(b.owner) }

func (b *Dogfight) Held(faction int) int { return b.held[faction] }

func (b *Dogfight) Forts() []Fort { return slices.Clone(b.forts) }

func (b *Dogfight) Pads() []Pad { return slices.Clone(b.pads) }

func (b *Dogfight) Events() []Event {
	out := b.events
	b.events = nil
	return out
}

func (b *Dogfight) holderOf(f Fort) int { return int(b.owner[f.Tile]) }

func (b *Dogfight) capitalOf(faction int) Fort {
	for _, f := range b.forts {
		if f.Capital && f.Home == faction {
			return f
		}
	}
	return b.forts[0]
}

func (b *Dogfight) planeSpeed(p *Plane) float64 {
	if b.boosting(p) {
		return b.rules.Speed * Boost
	}
	return b.rules.Speed
}

func (b *Dogfight) boosting(p *Plane) bool { return p.Clock < p.BoostUntil }

func (b *Dogfight) loopPhase(p *Plane) float64 {
	k := (p.Clock - p.LoopAt) / LoopSeconds
	if k >= 0 && k < 1 {
		return k
	}
	return -1
}

func (b *Dogfight) looping(p *Plane) bool { return b.loopPhase(p) >= 0 }

func (b *Dogfight) up(p *Plane) bool {
	k := b.loopPhase(p)
	return k >= loopUpFrom && k <= loopUpTo
}

func (b *Dogfight) loopReady(p *Plane) bool {
	return b.rules.Loop && p.Alive && !b.looping(p) && p.Clock >= p.LoopReadyAt
}

func (b *Dogfight) loop(p *Plane, heading float64) bool {
	if !b.loopReady(p) {
		return false
	}
	p.LoopAt = p.Clock
	p.LoopFrom = p.Heading
	p.LoopTo = wrap(heading)
	p.Want = p.LoopTo
	p.LoopReadyAt = p.Clock + LoopSeconds + b.rules.LoopRecharge
	return true
}

func (b *Dogfight) ownerAt(x, y float64) int {
	tile := b.ground.TileAt(x, y)
	if tile < 0 {
		return 0
	}
	return int(b.owner[tile])
}

func (b *Dogfight) steer(p *Plane, heading float64) {
	if b.looping(p) {
		p.Want = heading
		return
	}
	if math.Abs(angleDiff(heading, p.Heading)) > b.rules.LoopAngle*math.Pi/180 && b.loop(p, heading) {
		return
	}
	p.Want = heading
}

func (b *Dogfight) Command(plane int, c Command) {
	p := b.planes[plane]
	b.lagOf[plane] = max(0, b.time-c.View)
	p.Cmd = c.Seq
	for _, heading := range c.Steers {
		b.steer(p, heading)
	}
	if c.Loop && !b.looping(p) {
		b.loop(p, p.Heading+math.Pi)
	}
	for range c.Bombs {
		b.dropBomb(p)
	}
}

func (b *Dogfight) Advance(plane int, dt float64) {
	b.advance(b.planes[plane], dt)
}

func (b *Dogfight) advance(p *Plane, dt float64) {
	if !p.Alive {
		return
	}
	p.Clock += dt
	b.fly(p, dt)
	b.boostOver(p)
}

func (b *Dogfight) Freeze(plane int) { b.frozen.Add(plane) }

func (b *Dogfight) Thaw() { b.frozen.Clear() }

func (b *Dogfight) dropBomb(p *Plane) {
	if !p.Alive || p.Bombs <= 0 || b.looping(p) {
		return
	}
	p.Bombs--
	p.BombAt = b.time
	ahead := b.rules.Speed * BombThrow
	bm := bomb{
		x0: p.X, y0: p.Y, x: p.X + math.Cos(p.Heading)*ahead, y: p.Y + math.Sin(p.Heading)*ahead,
		at: b.time, lands: b.time + BombFall, faction: p.Faction, owner: p.ID, cmd: p.Cmd,
	}
	b.bombs = append(b.bombs, bm)
	b.events = append(b.events, Drop{Plane: p.ID, Cmd: p.Cmd, X0: bm.x0, Y0: bm.y0, X: bm.x, Y: bm.y, At: bm.at, Lands: bm.lands})
}

func (b *Dogfight) Step(dt float64) {
	b.time += dt
	b.record()
	for _, p := range b.planes {
		if !p.Alive {
			if b.ownerAt(p.ComebackX, p.ComebackY) != p.Faction && b.held[p.Faction] > 0 {
				b.placeComeback(p, false)
			}
			if b.time >= p.RespawnAt {
				b.spawn(p, false)
			}
			continue
		}
		if !b.frozen.Contains(p.ID) {
			b.advance(p, dt)
		}
		b.shoot(p)
		over := b.ownerAt(p.X, p.Y)
		p.Repairing = over == p.Faction && p.HP < maxHP
		if over == p.Faction {
			p.HP = math.Min(maxHP, p.HP+regenPerSec*dt)
			if p.Bombs < b.rules.Bombs {
				p.Reload += dt
				if p.Reload >= b.rules.Reload {
					p.Reload = 0
					p.Bombs++
				}
			}
		}
	}
	b.moveBullets(dt)
	b.landBombs()
	b.antiAir()
	b.burstShells()
}

func (b *Dogfight) placeComeback(p *Plane, first bool) {
	var own []Fort
	for _, f := range b.forts {
		if b.holderOf(f) == p.Faction {
			own = append(own, f)
		}
	}
	home := func(f Fort) int {
		if f.Capital && f.Home == p.Faction {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(own, func(a, c Fort) int {
		if d := home(c) - home(a); d != 0 {
			return d
		}
		da, dc := b.nearestEnemy(p, a.X, a.Y), b.nearestEnemy(p, c.X, c.Y)
		switch {
		case dc > da:
			return 1
		case dc < da:
			return -1
		}
		return 0
	})
	base := b.capitalOf(p.Faction)
	if len(own) > 0 {
		base = own[0]
	}
	x, y := base.X, base.Y
	safe := !first && b.rules.SafeComeback
	if b.holderOf(base) != p.Faction || (safe && b.nearestEnemy(p, x, y) < safeComeback) {
		var land []int
		for i, o := range b.owner {
			if int(o) == p.Faction {
				land = append(land, i)
			}
		}
		switch {
		case len(land) > 0 && !safe:
			pick := land[int(b.random.Float64()*float64(len(land)))]
			x, y = b.ground.Xs[pick], b.ground.Ys[pick]
		case safe:
			best := -1.0
			for range comebackTries {
				var pick int
				if len(land) > 0 {
					pick = land[int(b.random.Float64()*float64(len(land)))]
				} else {
					pick = int(b.random.Float64() * float64(b.ground.Count()))
				}
				if far := b.nearestEnemy(p, b.ground.Xs[pick], b.ground.Ys[pick]); far > best {
					best = far
					x, y = b.ground.Xs[pick], b.ground.Ys[pick]
				}
			}
		}
	}
	p.ComebackX, p.ComebackY = x, y
}

func (b *Dogfight) spawn(p *Plane, first bool) {
	cx := (b.ground.MinX + b.ground.MaxX) / 2
	cy := (b.ground.MinY + b.ground.MaxY) / 2
	p.X, p.Y = p.ComebackX, p.ComebackY
	p.Heading = math.Atan2(cy-p.Y, cx-p.X) + (b.random.Float64()-0.5)*0.6
	p.Want = p.Heading
	p.Turn = 0
	p.HP = maxHP
	p.Alive = true
	if !first && b.rules.DeathCostsBombs {
		p.Bombs = 0
	} else {
		p.Bombs = b.rules.Bombs
	}
	p.Reload = 0
	p.ShieldUntil = b.time + b.rules.Shield
	p.LoopAt = p.Clock - 10
	p.LoopReadyAt = p.Clock
	p.BoostUntil = p.Clock - 10
}

func (b *Dogfight) nearestEnemy(p *Plane, x, y float64) float64 {
	near := math.Inf(1)
	for _, o := range b.planes {
		if o.Faction == p.Faction || !o.Alive {
			continue
		}
		near = math.Min(near, math.Hypot(o.X-x, o.Y-y))
	}
	return near
}

func (b *Dogfight) fly(p *Plane, dt float64) {
	if k := b.loopPhase(p); k >= 0 {
		speed := b.planeSpeed(p)
		c := math.Cos(math.Pi * k)
		from, to := math.Max(0, c), math.Max(0, -c)
		p.X += (math.Cos(p.LoopFrom)*from + math.Cos(p.LoopTo)*to) * speed * dt
		p.Y += (math.Sin(p.LoopFrom)*from + math.Sin(p.LoopTo)*to) * speed * dt
		if k < 0.5 {
			p.Heading = p.LoopFrom
		} else {
			p.Heading = p.LoopTo
		}
		if p.Clock+dt >= p.LoopAt+LoopSeconds {
			p.Heading = p.LoopTo
		}
		p.Turn = 0
		return
	}
	g := b.ground
	want := p.Want
	if p.X < g.MinX-boundsMargin || p.X > g.MaxX+boundsMargin || p.Y < g.MinY-boundsMargin || p.Y > g.MaxY+boundsMargin {
		want = math.Atan2((g.MinY+g.MaxY)/2-p.Y, (g.MinX+g.MaxX)/2-p.X)
		p.Want = want
	}
	rate := b.rules.TurnRate
	turn := math.Max(-rate*dt, math.Min(rate*dt, angleDiff(want, p.Heading)))
	p.Heading = wrap(p.Heading + turn)
	p.Turn = 0
	if dt > 0 {
		p.Turn = turn / dt
	}
	speed := b.planeSpeed(p)
	p.X += math.Cos(p.Heading) * speed * dt
	p.Y += math.Sin(p.Heading) * speed * dt
}

func (b *Dogfight) boostOver(p *Plane) {
	for k, pad := range b.pads {
		if p.Clock < p.PadReady[k] {
			continue
		}
		if sq(pad.X-p.X)+sq(pad.Y-p.Y) > PadRadius*PadRadius {
			continue
		}
		p.PadReady[k] = p.Clock + padSpent
		p.BoostUntil = p.Clock + BoostSeconds
	}
}

type seen struct {
	t, x, y float64
	visible bool
}

func (b *Dogfight) seenFrom(shooter, p *Plane) seen {
	lag := math.Min(maxUnlag, b.lagOf[shooter.ID])
	if lag <= 0 {
		return seen{t: b.time, x: p.X, y: p.Y, visible: p.Alive && !b.up(p)}
	}
	then := b.pastOf(p, lag)
	then.visible = p.Alive && then.visible
	return then
}

func (b *Dogfight) shoot(p *Plane) {
	if b.time < p.GunAt || b.looping(p) {
		return
	}
	var best *Plane
	bestD := float64(gunRange)
	var aimX, aimY float64
	for _, o := range b.planes {
		if !o.Alive || o.Faction == p.Faction {
			continue
		}
		s := b.seenFrom(p, o)
		if !s.visible {
			continue
		}
		dx, dy := s.x-p.X, s.y-p.Y
		d := math.Hypot(dx, dy)
		if d > bestD || math.Abs(angleDiff(math.Atan2(dy, dx), p.Heading)) > gunCone {
			continue
		}
		best, bestD, aimX, aimY = o, d, s.x, s.y
	}
	if best == nil {
		return
	}
	p.GunAt = b.time + gunGap
	aim := math.Atan2(aimY-p.Y, aimX-p.X)
	spread := (b.random.Float64() - 0.5) * 0.08
	dir := p.Heading + angleDiff(aim, p.Heading)*0.5 + spread
	bl := bullet{
		x: p.X + math.Cos(p.Heading)*1.2, y: p.Y + math.Sin(p.Heading)*1.2,
		vx: math.Cos(dir) * bulletSpeed, vy: math.Sin(dir) * bulletSpeed,
		until: b.time + bulletLife, faction: p.Faction, owner: p.ID, target: best.ID, cmd: p.Cmd,
	}
	b.bullets = append(b.bullets, bl)
	b.events = append(b.events, Shot{Plane: p.ID, Cmd: p.Cmd, X: bl.x, Y: bl.y, VX: bl.vx, VY: bl.vy, Target: best.ID, At: b.time})
}

func (b *Dogfight) moveBullets(dt float64) {
	kept := b.bullets[:0]
	for _, bl := range b.bullets {
		shooter, target := b.planes[bl.owner], b.planes[bl.target]
		if target.Alive {
			s := b.seenFrom(shooter, target)
			want := math.Atan2(s.y-bl.y, s.x-bl.x)
			now := math.Atan2(bl.vy, bl.vx)
			turn := math.Max(-bulletHoming*dt, math.Min(bulletHoming*dt, angleDiff(want, now)))
			bl.vx = math.Cos(now+turn) * bulletSpeed
			bl.vy = math.Sin(now+turn) * bulletSpeed
		}
		bl.x += bl.vx * dt
		bl.y += bl.vy * dt
		spent := b.time >= bl.until
		if !spent {
			for _, p := range b.planes {
				if p.Faction == bl.faction {
					continue
				}
				s := b.seenFrom(shooter, p)
				if !s.visible || sq(s.x-bl.x)+sq(s.y-bl.y) > planeRadius*planeRadius {
					continue
				}
				spent = true
				b.damage(p, gunDamage, bl.owner, int64(bl.cmd))
				break
			}
		}
		if !spent {
			kept = append(kept, bl)
		}
	}
	b.bullets = kept
}

func (b *Dogfight) damage(p *Plane, amount float64, by int, bullet int64) {
	if !p.Alive || b.time < p.ShieldUntil || b.up(p) {
		return
	}
	p.HP -= amount
	b.events = append(b.events, Hit{Plane: p.ID, By: by, Bullet: bullet, HP: math.Max(0, p.HP), At: b.time})
	if p.HP > 0 {
		return
	}
	p.Alive = false
	p.Deaths++
	p.DownAt = b.time
	p.RespawnAt = b.time + b.rules.Knockout
	b.placeComeback(p, false)
	if by >= 0 {
		if killer := b.planes[by]; killer.Faction != p.Faction {
			killer.Kills++
			killer.Bombs = b.rules.Bombs
		}
	}
	b.events = append(b.events, Kill{Plane: p.ID, By: by, At: b.time, ComebackX: p.ComebackX, ComebackY: p.ComebackY, RespawnAt: p.RespawnAt})
}

func (b *Dogfight) landBombs() {
	kept := b.bombs[:0]
	for _, bm := range b.bombs {
		if b.time < bm.lands {
			kept = append(kept, bm)
			continue
		}
		b.scratch = b.ground.tilesWithin(bm.x, bm.y, b.rules.BombRadius, b.scratch)
		var changed []int
		for _, i := range b.scratch {
			if int(b.owner[i]) == bm.faction {
				continue
			}
			b.held[b.owner[i]]--
			b.owner[i] = uint8(bm.faction) //nolint:gosec // a match has a few teams.
			b.held[bm.faction]++
			changed = append(changed, i)
		}
		b.events = append(b.events, Landing{Plane: bm.owner, Cmd: bm.cmd, X: bm.x, Y: bm.y, Faction: bm.faction, At: b.time, Tiles: changed})
		for k := range b.forts {
			if slices.Contains(changed, b.forts[k].Tile) {
				b.forts[k].nextAt = b.time + flakEvery
			}
		}
	}
	b.bombs = kept
}

func (b *Dogfight) antiAir() {
	strength := b.rules.AntiAir
	if strength <= 0 {
		return
	}
	for k := range b.forts {
		f := &b.forts[k]
		holder := b.holderOf(*f)
		if holder == 0 {
			continue
		}
		var target *Plane
		bestD := float64(AARange)
		for _, p := range b.planes {
			if !p.Alive || p.Faction == holder || b.looping(p) {
				continue
			}
			if d := math.Hypot(p.X-f.X, p.Y-f.Y); d < bestD {
				bestD = d
				target = p
			}
		}
		if target == nil || b.time < f.nextAt {
			continue
		}
		f.nextAt = b.time + flakEvery/strength
		x, y := target.X, target.Y
		if b.rules.FortLead {
			x, y = b.aimAt(target, flakFlight)
		}
		miss := flakMiss * math.Sqrt(b.random.Float64())
		a := b.random.Float64() * math.Pi * 2
		s := shell{
			x0: f.X, y0: f.Y, x: x + math.Cos(a)*miss, y: y + math.Sin(a)*miss,
			at: b.time, bursts: b.time + flakFlight, faction: holder, target: target.ID,
		}
		b.shells = append(b.shells, s)
		b.events = append(b.events, Shell{X0: s.x0, Y0: s.y0, X: s.x, Y: s.y, At: s.at, Bursts: s.bursts, Faction: holder, Target: target.ID})
	}
}

func (b *Dogfight) aimAt(p *Plane, seconds float64) (float64, float64) {
	ax, ay := b.ahead(p, seconds)
	then := b.pastOf(p, flakWindow)
	span := b.time - then.t
	if span < 0.05 {
		return ax, ay
	}
	vx, vy := (p.X-then.x)/span, (p.Y-then.y)/span
	if math.Hypot(vx, vy) > b.rules.Speed*Boost*1.2 {
		return ax, ay
	}
	mx, my := p.X+vx*seconds, p.Y+vy*seconds
	return ax + (mx-ax)*flakMean, ay + (my-ay)*flakMean
}

func (b *Dogfight) pastOf(p *Plane, back float64) seen {
	n := min(b.trackAt, history)
	if n == 0 {
		return seen{t: b.time, x: p.X, y: p.Y, visible: p.Alive && !b.up(p)}
	}
	o := 0
	for k := range n {
		o = (p.ID*history + ((b.trackAt-1-k)%history+history)%history) * 5
		if b.track[o] <= b.time-back {
			break
		}
	}
	return seen{t: b.track[o], x: b.track[o+1], y: b.track[o+2], visible: b.track[o+4] > 0}
}

func (b *Dogfight) ahead(p *Plane, seconds float64) (float64, float64) {
	speed := b.planeSpeed(p)
	x, y, heading := p.X, p.Y, p.Heading
	const steps = 12
	dt := seconds / steps
	for range steps {
		heading += p.Turn * dt / 2
		x += math.Cos(heading) * speed * dt
		y += math.Sin(heading) * speed * dt
		heading += p.Turn * dt / 2
	}
	return x, y
}

func (b *Dogfight) burstShells() {
	kept := b.shells[:0]
	for _, s := range b.shells {
		if b.time < s.bursts {
			kept = append(kept, s)
			continue
		}
		for _, p := range b.planes {
			if !p.Alive || p.Faction == s.faction {
				continue
			}
			d := math.Hypot(p.X-s.x, p.Y-s.y)
			if d > flakBurst || b.up(p) {
				continue
			}
			b.damage(p, flakDamage*math.Min(1.5, b.rules.AntiAir)*(1-0.5*d/flakBurst), -1, -1)
		}
	}
	b.shells = kept
}

func (b *Dogfight) record() {
	at := b.trackAt % history
	b.trackAt++
	for k, p := range b.planes {
		o := (k*history + at) * 5
		b.track[o] = b.time
		b.track[o+1] = p.X
		b.track[o+2] = p.Y
		b.track[o+3] = p.Heading
		b.track[o+4] = 0
		if p.Alive && !b.up(p) {
			b.track[o+4] = 1
		}
	}
}

func padsOf(g *Ground, teams int) []Pad {
	random := rand.New(rand.NewPCG(7, 7)) //nolint:gosec // fixed spots, not a secret.
	_, middles := g.splitTiles(g.everyCell(), 2*teams+1, random)
	pads := make([]Pad, 0, len(middles))
	for _, tile := range middles {
		if tile >= 0 {
			pads = append(pads, Pad{X: g.Xs[tile], Y: g.Ys[tile]})
		}
	}
	return pads
}

func fortsOf(g *Ground, owner []uint8, capitals []int, count int, random *rand.Rand) []Fort {
	var forts []Fort
	for k, capital := range capitals {
		faction := k + 1
		if capital < 0 {
			continue
		}
		forts = append(forts, Fort{Tile: capital, X: g.Xs[capital], Y: g.Ys[capital], Capital: true, Home: faction})
		if count <= 1 {
			continue
		}
		var half []int
		for i, o := range owner {
			if int(o) == faction {
				half = append(half, i)
			}
		}
		_, middles := g.splitTiles(half, count, random)
		far := func(t int) float64 { return math.Hypot(g.Xs[t]-g.Xs[capital], g.Ys[t]-g.Ys[capital]) }
		var others []int
		for _, t := range middles {
			if t >= 0 && t != capital {
				others = append(others, t)
			}
		}
		slices.SortStableFunc(others, func(a, c int) int {
			switch {
			case far(c) > far(a):
				return 1
			case far(c) < far(a):
				return -1
			}
			return 0
		})
		for _, tile := range others[:min(len(others), count-1)] {
			forts = append(forts, Fort{Tile: tile, X: g.Xs[tile], Y: g.Ys[tile], Home: faction})
		}
	}
	return forts
}

func wrap(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a < -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func angleDiff(to, from float64) float64 { return wrap(to - from) }
