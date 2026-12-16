import {AA_RANGE, angleDiff, Dogfight, BOMB_FALL, type Bomb, type Bullet, type Command, type Events, type Fort, type Layout, PLANE_RADIUS, type Plane, type Shell, TICK, TICK_STEPS, wrap} from "./dogfight.ts"
import type {Province} from "./province.ts"
import {IDENTITY} from "./draw.ts"
import {TAKEOVER_SEQ} from "./oneTab.ts"
import {tuningOf} from "./tuning.ts"
import {PeakHold, settle, settleAngle, softAhead} from "./smooth.ts"
import {netStats} from "../netStats.ts"
import type {PlaneCommand, PlaneEvent, PlaneMatch, PlaneState, PlaneTick} from "../../../backends/minigames.ts"

const BULLET_LIFE = 0.32
const SMOOTH = 0.15
const SETTLE_SPEED = 0.4
const SETTLE_TURN = 3
const SETTLE_GROW = 1.5
const TELEPORT = 8
const RIVAL_SMOOTH = 0.12
const RIVAL_SEAM = 0.05
const RIVAL_SETTLE_SPEED = 0.6
const RIVAL_JUMP = 0.25
const EXTRAPOLATE_FREE = 0.1
const EXTRAPOLATE = 0.25
const DELAY_HOLD = 5
const DELAY_GROWS = 0.15
const DELAY_SHRINKS = 0.05
const MAX_OWED = 8 * TICK
const STEERS_AT_MOST = 8

type Snapshot = {time: number, recv: number, planes: PlaneState[]}
type Other = {
    err: {x: number, y: number}
    raw: {x: number, y: number, vx: number, vy: number, alive: boolean} | undefined
    killedAt: number
    down: {downAt: number, respawnAt: number, comebackX: number, comebackY: number}
    loopHeard: number
}
type Queued = {time: number, run: () => void}
type Prediction = {bomb: Bomb, landed: boolean, tiles: number[]}

export type NetLog = {
    frames: number[][]
    inputs: {frames: number, ms: number}[]
    corrections: number[][]
    shown: Record<string, number>
    jumps: number
}

class MirrorDogfight extends Dogfight {
    sink: {steer(h: number): void, bomb(): boolean, loop(): boolean} | undefined

    steer(heading: number) {
        this.sink?.steer(heading)
    }

    dropBomb(plane: Plane): boolean {
        return plane === this.player && this.sink ? this.sink.bomb() : false
    }

    loop(plane: Plane, heading: number): boolean {
        void heading
        return plane === this.player && this.sink ? this.sink.loop() : false
    }
}

export type Link = {
    send(command: PlaneCommand): void
    rtt(): number
}

export class NetPlay {
    readonly mirror: MirrorDogfight
    private readonly predictor: Dogfight
    readonly seat: number
    private readonly seats: number[]
    private readonly localOf: number[] = []
    private readonly factions: number[]
    readonly matchId: string
    private readonly serverOwner: Uint8Array
    private snaps: Snapshot[] = []
    private offset = NaN
    private samples: {recv: number, sample: number, late: number}[] = []
    private delay = 0.1
    private delayPeak = new PeakHold(DELAY_HOLD)
    private base: Plane | undefined
    private baseTime = 0
    private baseShift = 0
    private ack = -1
    private cmds: (Command & {dropped: number})[] = []
    private predicted: Plane | undefined
    private acc = 0
    private seq = 0
    private pending = {steers: [] as number[], loop: false, bombs: 0}
    private err = {x: 0, y: 0, h: 0}
    private readonly others: Other[]
    private queue: Queued[] = []
    private predictions = new Map<number, Prediction>()
    private sweepAt = 0
    private wasAlive = true
    private shownHitAt = -10
    private readonly sureHits = new Set<number>()
    private lastBombs = -1
    private readonly started = performance.now()
    readonly log: NetLog = {frames: [], inputs: [], corrections: [], shown: {}, jumps: 0}
    private inputs: {at: number, h: number, frames: number, heading: number}[] = []
    playing = false
    readonly watching: boolean
    private readonly you: number

    constructor(
        province: Province,
        match: PlaneMatch,
        private readonly link: Link,
        private readonly handlers: Events,
        private readonly paint: (tiles: number[], faction: number) => void,
        colourSeat = match.plane,
    ) {
        this.seat = match.plane
        this.watching = match.watching
        this.you = match.watching ? -1 : 0
        this.seq = match.heard
        this.seats = [match.plane, ...match.pilots.map((_, k) => k).filter((k) => k !== match.plane)]
        this.seats.forEach((seat, k) => this.localOf[seat] = k)
        this.others = this.seats.map(() => ({err: {x: 0, y: 0}, raw: undefined, killedAt: -Infinity, down: {downAt: -10, respawnAt: 0, comebackX: 0, comebackY: 0}, loopHeard: NaN}))
        this.matchId = match.matchId
        const own = match.pilots[colourSeat].team
        const teams = [own, ...match.teams.map((_, k) => k).filter((k) => k !== own)]
        this.factions = [0]
        teams.forEach((team, k) => this.factions[team + 1] = k + 1)
        const rules = tuningOf(match.rules)
        const flags = teams.map((team) => match.teams[team])
        const factions = this.seats.map((seat) => this.faction(match.pilots[seat].team + 1))
        if (province.count !== match.owners.length) throw new Error(`the province has ${province.count} tiles here, ${match.owners.length} on the server`)
        if (teams.length > IDENTITY.length) throw new Error(`${teams.length} teams, but the page draws at most ${IDENTITY.length}`)
        const layout = this.layoutOf(province, match)
        const events: Events = {...handlers, bulletDone: (b, hit) => this.shownBullet(b, hit)}
        this.mirror = new MirrorDogfight(province, flags, factions, rules, events, layout)
        const quiet = new Proxy({}, {get: () => () => undefined}) as Events
        this.predictor = new Dogfight(province, flags, factions, rules, quiet, layout)
        this.serverOwner = layout.owner.slice()
        this.mirror.sink = {
            steer: (h) => {
                const me = this.mirror.player
                if (Math.abs(angleDiff(h, me.want)) > 0.3 && !this.mirror.outside(me)) this.inputs.push({at: performance.now(), h, frames: 0, heading: me.heading})
                this.pending.steers.push(h)
            },
            bomb: () => {
                const me = this.mirror.player
                if (!me.alive || this.bombsLeft() - this.pending.bombs <= 0 || this.mirror.looping(me)) return false
                this.pending.bombs++
                return true
            },
            loop: () => {
                if (!this.mirror.loopReady(this.mirror.player)) return false
                this.pending.loop = true
                return true
            },
        }
    }

    private faction(f: number): number {
        return this.factions[f] ?? 0
    }

    private plane(id: number): number {
        return id < 0 ? -1 : this.localOf[id] ?? -1
    }

    private layoutOf(province: Province, match: PlaneMatch): Layout {
        const owner = Uint8Array.from(match.owners, (f) => this.faction(f))
        const forts: Fort[] = match.forts.map(({tile, capital, home}) => ({
            tile, x: province.xs[tile], y: province.ys[tile], capital, home: this.faction(home), nextAt: 0, aim: 0,
        }))
        return {owner, forts, pads: match.pads}
    }

    seatOf(plane: number): number {
        return this.seats[plane] ?? -1
    }

    // As the server counts them: 0 for nobody, else a team's index plus one.
    serverOwners(): number[] {
        const teamOf: number[] = []
        this.factions.forEach((local, server) => teamOf[local] = server)
        return Array.from(this.serverOwner, (local) => teamOf[local] ?? 0)
    }

    adopt(previous: NetPlay) {
        this.offset = previous.offset
        this.samples = previous.samples
        this.delay = previous.delay
        this.delayPeak = previous.delayPeak
        this.snaps = previous.snaps.map((snap) => ({...snap, planes: this.seats.map((seat) => snap.planes[previous.localOf[seat]])}))
    }

    resync(match: PlaneMatch) {
        const m = this.mirror
        this.seq = Math.max(this.seq, match.heard)
        const layout = this.layoutOf(m.province, match)
        this.serverOwner.set(layout.owner)
        m.owner.set(this.serverOwner)
        m.held.fill(0)
        for (let i = 0; i < m.owner.length; i++) m.held[m.owner[i]]++
        m.forts.length = 0
        m.forts.push(...layout.forts)
        this.snaps = []
        this.cmds = []
        this.ack = -1
        this.base = undefined
        this.predicted = undefined
        this.queue = []
        this.predictions.clear()
        m.bombs = []
        m.shells = []
        m.bullets = []
        this.offset = NaN
        this.samples = []
    }

    paintAll() {
        for (let f = 0; f < this.mirror.held.length; f++) {
            const tiles: number[] = []
            for (let i = 0; i < this.mirror.owner.length; i++) if (this.mirror.owner[i] === f) tiles.push(i)
            if (tiles.length) this.paint(tiles, f)
        }
    }

    private bombsLeft(): number {
        const base = this.base
        if (!base) return 0
        let dropped = 0
        for (const c of this.cmds) dropped += c.dropped
        return base.bombs - dropped
    }

    serverNow(): number {
        return performance.now() / 1000 + this.offset
    }

    receive(m: PlaneTick) {
        const recv = performance.now() / 1000
        const sample = m.time - recv
        if (Number.isNaN(this.offset)) this.offset = sample
        this.samples.push({recv, sample, late: recv + this.offset - m.time})
        while (this.samples.length > 0 && this.samples[0].recv < recv - 3) this.samples.shift()
        const ordered = this.seats.map((seat) => m.planes[seat])
        this.snaps.push({time: m.time, recv, planes: ordered})
        while (this.snaps.length > 2 && this.snaps[1].time < m.time - 2) this.snaps.shift()
        const w = this.mirror.time
        for (const e of m.events) this.event(e, w)
        if (!this.watching) this.reconcile(ordered[0], m.time, m.ack, w)
    }

    private reconcile(state: PlaneState, time: number, ack: number, w: number) {
        const before = this.predicted ? this.partial() : undefined
        const base = this.base ?? clonePlane(this.mirror.player)
        assignPlane(base, state)
        this.base = base
        this.baseTime = time
        this.baseShift = w - time
        if (ack > this.seq) this.seq = ack + TAKEOVER_SEQ
        this.ack = ack
        this.cmds = this.cmds.filter((c) => c.seq > ack)
        const p = clonePlane(base)
        for (const c of this.cmds) this.predictTick(p, c, false)
        this.predicted = p
        if (before) {
            const after = this.partial()
            const dx = before.x - after.x, dy = before.y - after.y
            const d = Math.hypot(dx, dy)
            if (before.alive === after.alive && d > 0.002) netStats.corrected(d)
            if (d > TELEPORT || before.alive !== after.alive) {
                this.err = {x: 0, y: 0, h: 0}
            } else {
                if (d > 0.002) this.log.corrections.push([performance.timeOrigin + performance.now(), Math.round(d * 1000) / 1000])
                this.err.x += dx
                this.err.y += dy
                this.err.h = wrap(this.err.h + angleDiff(before.heading, after.heading))
                if (Math.hypot(this.err.x, this.err.y) > TELEPORT) this.err = {x: 0, y: 0, h: 0}
            }
        }
        if (this.lastBombs >= 0 && state.bombs > this.lastBombs && state.alive && this.wasAlive) this.handlers.reloaded({...this.mirror.player, bombs: state.bombs})
        this.lastBombs = state.bombs
    }

    private event(e: PlaneEvent, w: number) {
        const m = this.mirror
        switch (e.kind) {
            case "shot": {
                const {plane: owner, cmd: id, vx, vy, target, at: time} = e
                const shooter = this.plane(owner)
                if (shooter === this.you) return
                this.later(time, () => {
                    const p = m.planes[shooter]
                    if (!p.alive) return
                    const x = p.x + Math.cos(p.heading) * 1.2, y = p.y + Math.sin(p.heading) * 1.2
                    const aimed = m.planes[this.plane(target)]
                    const speed = Math.hypot(vx, vy)
                    const dir = aimed?.alive ? Math.atan2(aimed.y - y, aimed.x - x) : Math.atan2(vy, vx)
                    const b: Bullet = {
                        x, y, vx: Math.cos(dir) * speed, vy: Math.sin(dir) * speed,
                        until: m.time + BULLET_LIFE, faction: p.faction, owner: shooter, target: this.plane(target), id,
                    }
                    m.bullets.push(b)
                    this.handlers.shot(p)
                })
                return
            }
            case "hit": {
                const {plane: id, by, bullet, at: time} = e
                const plane = this.plane(id), shooter = this.plane(by)
                if (plane === this.you) {
                    if (this.sureHits.size > 32) this.sureHits.clear()
                    if (bullet >= 0 && shooter > 0) this.sureHits.add(bullet)
                    m.player.hitAt = w
                    this.handlers.hit(m.player, shooter)
                } else if (shooter === this.you) {
                    if (w - this.shownHitAt > 0.15) {
                        m.planes[plane].hitAt = w
                        this.handlers.hit(m.planes[plane], 0)
                    }
                } else this.later(time, () => {
                    m.planes[plane].hitAt = m.time
                })
                return
            }
            case "kill": {
                const {plane: id, by, at: time, comebackX: cx, comebackY: cy, respawnAt} = e
                const plane = m.planes[this.plane(id)]
                const killer = by >= 0 ? m.planes[this.plane(by)] : undefined
                if (plane.id !== this.you) {
                    this.others[plane.id].killedAt = time
                    this.others[plane.id].down = {downAt: w, respawnAt: w + (respawnAt - time), comebackX: cx, comebackY: cy}
                }
                if (!plane.alive) return
                plane.alive = false
                plane.hp = 0
                plane.downAt = w
                plane.respawnAt = w + (respawnAt - time)
                plane.comebackX = cx
                plane.comebackY = cy
                if (killer) killer.bombs = m.maxBombs
                this.handlers.killed(plane, killer)
                return
            }
            case "drop": {
                const {plane: owner, cmd: id, x0, y0, x, y, at, lands} = e
                const who = this.plane(owner)
                if (who === this.you) {
                    if (!this.predictions.has(id)) {
                        const bomb: Bomb = {x0, y0, x, y, at: w, lands: w + (lands - at), faction: 1, owner: 0, id}
                        this.predictions.set(id, {bomb, landed: false, tiles: []})
                        m.bombs.push(bomb)
                        this.handlers.bombDropped(bomb)
                    }
                    return
                }
                this.later(at, () => {
                    const bomb: Bomb = {x0, y0, x, y, at, lands, faction: m.planes[who].faction, owner: who, id}
                    m.bombs.push(bomb)
                    this.handlers.bombDropped(bomb)
                })
                return
            }
            case "landing": {
                const {plane: owner, cmd: id, x, y, team: f, at: time, tiles} = e
                const faction = this.faction(f)
                for (const t of tiles) this.serverOwner[t] = faction
                const who = this.plane(owner)
                if (who === this.you) {
                    this.confirm(id, tiles, x, y)
                    return
                }
                this.later(time, () => {
                    const k = m.bombs.findIndex((b) => b.owner === who && b.id === id)
                    const bomb = k >= 0 ? m.bombs.splice(k, 1)[0] : {x0: x, y0: y, x, y, at: time - BOMB_FALL, lands: time, faction, owner: who, id}
                    this.land(tiles, faction, bomb)
                })
                return
            }
            case "shell": {
                const {x0, y0, x, y, at, bursts, team: f, target} = e
                const aimed = this.plane(target)
                const make = (from: number, to: number): Shell => ({x0, y0, x, y, at: from, bursts: to, faction: this.faction(f), target: aimed})
                if (aimed === this.you) {
                    const burstsHere = w + (bursts - this.predictedTime())
                    const shell = make(burstsHere - (bursts - at), burstsHere)
                    m.shells.push(shell)
                    this.handlers.shellFired(shell)
                } else this.later(at, () => {
                    const shell = make(at, bursts)
                    m.shells.push(shell)
                    this.handlers.shellFired(shell)
                })
                return
            }
        }
    }

    private later(time: number, run: () => void) {
        if (time <= this.mirror.time) run()
        else this.queue.push({time, run})
    }

    private confirm(id: number, tiles: number[], x: number, y: number) {
        const m = this.mirror
        const p = this.predictions.get(id)
        if (!p || !p.landed) {
            const k = m.bombs.findIndex((b) => b.owner === 0 && b.id === id)
            const bomb = k >= 0 ? m.bombs.splice(k, 1)[0] : {x0: x, y0: y, x, y, at: m.time - BOMB_FALL, lands: m.time, faction: 1, owner: 0, id}
            this.predictions.delete(id)
            this.land(tiles, 1, bomb)
            return
        }
        this.predictions.delete(id)
        const told = new Set(tiles)
        const wrong = p.tiles.filter((t) => !told.has(t))
        const guessed = new Set(p.tiles)
        const missed = tiles.filter((t) => !guessed.has(t))
        this.set(wrong.map((t) => [t, this.serverOwner[t]]))
        this.set(missed.map((t) => [t, 1]))
    }

    private set(changes: [number, number][]) {
        const m = this.mirror
        const by = new Map<number, number[]>()
        for (const [t, f] of changes) {
            if (m.owner[t] === f) continue
            m.held[m.owner[t]]--
            m.owner[t] = f
            m.held[f]++
            by.set(f, [...(by.get(f) ?? []), t])
        }
        for (const [f, tiles] of by) this.paint(tiles, f)
    }

    private land(tiles: number[], faction: number, bomb: Bomb): number[] {
        const m = this.mirror
        const holders = m.forts.map((f) => m.holderOf(f))
        const changed: number[] = [], previous: number[] = []
        for (const t of tiles) {
            if (m.owner[t] === faction) continue
            previous.push(m.owner[t])
            m.held[m.owner[t]]--
            m.owner[t] = faction
            m.held[faction]++
            changed.push(t)
        }
        this.handlers.bombLanded(bomb, changed, previous)
        m.forts.forEach((fort: Fort, k) => {
            if (m.holderOf(fort) !== holders[k]) this.handlers.fortTaken(fort, holders[k])
        })
        return changed
    }

    private predictTick(p: Plane, c: Command & {dropped: number}, fresh: boolean) {
        const loopAt = p.loopAt, boost = p.boostUntil
        this.predictor.command(p, {...c, bombs: 0})
        if (fresh) {
            const me = this.mirror.player
            if (p.loopAt !== loopAt) this.handlers.looped(me)
            for (let k = 0; k < c.bombs; k++) {
                if (!p.alive || this.bombsLeft() - c.dropped <= 0 || this.predictor.looping(p)) continue
                c.dropped++
                const ahead = this.mirror.bombAhead
                const w = this.mirror.time
                const bomb: Bomb = {
                    x0: p.x, y0: p.y, x: p.x + Math.cos(p.heading) * ahead, y: p.y + Math.sin(p.heading) * ahead,
                    at: w, lands: w + BOMB_FALL, faction: 1, owner: 0, id: c.seq,
                }
                this.predictions.set(c.seq, {bomb, landed: false, tiles: []})
                this.mirror.bombs.push(bomb)
                this.handlers.bombDropped(bomb)
            }
        }
        for (let s = 0; s < TICK_STEPS; s++) this.predictor.advance(p, TICK / TICK_STEPS)
        if (fresh && p.boostUntil !== boost) this.handlers.boosted(this.mirror.player, 0)
    }

    private partial(): Plane {
        const p = clonePlane(this.predicted!)
        for (const h of this.pending.steers) this.predictor.steerPlane(p, h)
        if (this.pending.loop && !this.predictor.looping(p)) this.predictor.loop(p, p.heading + Math.PI)
        const step = TICK / TICK_STEPS
        let left = this.acc
        while (left > 1e-6) {
            const dt = Math.min(step, left)
            this.predictor.advance(p, dt)
            left -= dt
        }
        return p
    }

    takeOver() {
        this.seq = Math.max(this.seq, this.ack + TAKEOVER_SEQ)
    }

    private predictedTime(): number {
        return this.baseTime + this.cmds.length * TICK + this.acc
    }

    private send() {
        this.seq++
        const c = {seq: this.seq, steers: this.pending.steers.slice(-STEERS_AT_MOST), loop: this.pending.loop, bombs: this.pending.bombs, view: this.mirror.time, dropped: 0}
        this.pending = {steers: [], loop: false, bombs: 0}
        this.link.send({seq: c.seq, steers: c.steers, loop: c.loop, bombs: c.bombs, view: c.view})
        this.cmds.push(c)
        if (this.predicted) this.predictTick(this.predicted, c, true)
    }

    frame() {
        const m = this.mirror
        const now = performance.now()
        const dt = this.lastFrame ? Math.min(1, (now - this.lastFrame) / 1000) : 0
        this.lastFrame = now
        if (Number.isNaN(this.offset)) return
        this.clock(dt)
        const w = this.serverNow() - this.delay
        const frameDt = Math.max(0, w - m.time)
        m.time = w
        if (this.playing && this.base) {
            this.acc = Math.min(this.acc + dt, MAX_OWED)
            while (this.acc >= TICK) {
                this.acc -= TICK
                this.send()
            }
        }
        this.queue.sort((a, b) => a.time - b.time)
        while (this.queue.length > 0 && this.queue[0].time <= w) this.queue.shift()!.run()
        this.drawYou(dt)
        for (let k = this.watching ? 0 : 1; k < m.planes.length; k++) this.drawOther(k, dt)
        this.measureOthers(w)
        m.player.cmd = this.seq
        if (m.player.alive && !this.watching) m.fire(m.player)
        for (let left = frameDt; left > 1e-6; left -= TICK / TICK_STEPS) {
            this.steerSureHits()
            m.moveShots(Math.min(left, TICK / TICK_STEPS))
        }
        this.landGuesses()
        this.burstShells()
        this.aimForts()
        if (performance.now() > this.sweepAt) this.sweep()
        this.record()
    }

    private clock(dt: number) {
        if (this.samples.length === 0) return
        let best = -Infinity
        for (const s of this.samples) best = Math.max(best, s.sample)
        const gap = best - this.offset
        if (Math.abs(gap) > 0.3) this.offset = best
        else this.offset += Math.max(-0.05 * dt, Math.min(0.05 * dt, gap))
        const late = this.samples.map((s) => s.late).sort((a, b) => a - b)
        const p90 = late[Math.min(late.length - 1, Math.floor(late.length * 0.9))]
        const want = this.delayPeak.push(performance.now() / 1000, Math.max(0.05, Math.min(0.3, TICK + Math.max(0, p90) + 0.01)))
        this.delay += want > this.delay ? Math.min(want - this.delay, DELAY_GROWS * dt) : Math.max(want - this.delay, -DELAY_SHRINKS * dt)
    }

    private drawYou(dt: number) {
        const m = this.mirror
        const me = m.player
        const base = this.base
        if (!base || !this.predicted) return
        const p = this.partial()
        const settled = settle(this.err, dt, SMOOTH, SETTLE_SPEED * this.mirror.planeSpeed(me), SETTLE_GROW)
        this.err = {...settled, h: settleAngle(this.err.h, dt, SMOOTH, SETTLE_TURN)}
        const wasAlive = me.alive
        const gunAt = me.gunAt, hitAt = me.hitAt
        assignPlane(me, {...p, padReady: p.padReady})
        me.gunAt = gunAt
        me.hitAt = hitAt
        me.x += this.err.x
        me.y += this.err.y
        me.heading = wrap(me.heading + this.err.h)
        me.want = wrap(me.want + this.err.h)
        const shift = this.baseShift
        me.shieldUntil = base.shieldUntil + shift
        me.respawnAt = base.respawnAt + shift
        me.downAt = base.downAt + shift
        me.bombs = this.bombsLeft()
        if (!wasAlive && me.alive) {
            this.err = {x: 0, y: 0, h: 0}
            this.handlers.respawned(me)
        }
        this.wasAlive = me.alive
        for (const input of this.inputs) {
            input.frames++
            const turned = Math.abs(angleDiff(input.h, me.heading)) < Math.abs(angleDiff(input.h, input.heading)) - 1e-4
            if (Math.abs(angleDiff(me.want, input.h)) < 1e-3 || turned || m.looping(me)) {
                this.log.inputs.push({frames: input.frames, ms: performance.now() - input.at})
                input.frames = -1
            }
        }
        this.inputs = this.inputs.filter((i) => i.frames >= 0 && i.frames < 30)
    }

    private drawOther(k: number, dt: number) {
        const m = this.mirror
        const plane = m.planes[k]
        const other = this.others[k]
        const w = m.time
        if (this.snaps.length === 0) return
        let i = this.snaps.length - 1
        while (i > 0 && this.snaps[i - 1].time > w) i--
        const s1 = this.snaps[i], s0 = this.snaps[Math.max(0, i - 1)]
        const a = s0.planes[k], b = s1.planes[k]
        const span = s1.time - s0.time
        const f = span > 1e-6 ? Math.max(0, Math.min(1, (w - s0.time) / span)) : 1
        const source = w >= s1.time ? b : a
        const wasAlive = plane.alive
        const hitAt = plane.hitAt
        assignPlane(plane, source)
        plane.hitAt = hitAt
        let x: number, y: number, heading: number
        if (a.alive && b.alive) {
            x = a.x + (b.x - a.x) * f
            y = a.y + (b.y - a.y) * f
            heading = a.heading + angleDiff(b.heading, a.heading) * f
            plane.want = a.want + angleDiff(b.want, a.want) * f
            plane.turn = a.turn + (b.turn - a.turn) * f
            plane.clock = a.clock + (b.clock - a.clock) * f
            if (b.loopAt > a.loopAt && plane.clock >= b.loopAt) Object.assign(plane, {loopAt: b.loopAt, loopFrom: b.loopFrom, loopTo: b.loopTo, loopReadyAt: b.loopReadyAt})
            if (b.boostUntil > a.boostUntil && plane.clock >= b.boostUntil - 2.5) plane.boostUntil = b.boostUntil
        } else {
            x = source.x
            y = source.y
            heading = source.heading
        }
        if (w > s1.time && source.alive) {
            const ahead = softAhead(w - s1.time, EXTRAPOLATE_FREE, EXTRAPOLATE)
            const speed = m.planeSpeed(plane)
            for (let s = 0; s < 4; s++) {
                heading += b.turn * ahead / 8
                x += Math.cos(heading) * speed * ahead / 4
                y += Math.sin(heading) * speed * ahead / 4
                heading += b.turn * ahead / 8
            }
        }
        let alive = source.alive
        if ((w >= s1.time ? s1.time : s0.time) <= other.killedAt) alive = false
        plane.alive = alive
        if (!alive) Object.assign(plane, other.down)
        const raw = other.raw
        other.err = settle(other.err, dt, RIVAL_SMOOTH, RIVAL_SETTLE_SPEED * m.planeSpeed(plane))
        let seam = false
        if (raw && raw.alive && alive) {
            const ex = raw.x + raw.vx * dt, ey = raw.y + raw.vy * dt
            const d = Math.hypot(ex - x, ey - y)
            if (d > RIVAL_SEAM && d < 6) {
                seam = true
                other.err.x += ex - x
                other.err.y += ey - y
                if (d > RIVAL_JUMP) this.log.jumps++
            }
        } else other.err = {x: 0, y: 0}
        const speed = m.planeSpeed(plane)
        const v = raw && raw.alive && alive && dt > 0 && !seam ? {x: (x - raw.x) / dt, y: (y - raw.y) / dt} : {x: Math.cos(heading) * speed, y: Math.sin(heading) * speed}
        const fast = Math.hypot(v.x, v.y) / speed
        if (fast > 1) {
            v.x /= fast
            v.y /= fast
        }
        other.raw = {x, y, vx: v.x, vy: v.y, alive}
        plane.x = x + other.err.x
        plane.y = y + other.err.y
        plane.heading = wrap(heading)
        if (!wasAlive && alive) this.handlers.respawned(plane)
        if (alive && plane.loopAt > m.clockOf(plane) - 0.05 && plane.loopAt <= m.clockOf(plane) && other.loopHeard !== plane.loopAt) {
            other.loopHeard = plane.loopAt
            this.handlers.looped(plane)
        }
    }

    private lastFrame = 0

    private measureOthers(w: number) {
        if (!netStats.measuring || this.snaps.length === 0 || this.mirror.planes.length <= (this.watching ? 0 : 1)) return
        const newest = this.snaps[this.snaps.length - 1].time
        netStats.drawn(this.delay * 1000, w > newest + EXTRAPOLATE ? "frozen" : w > newest ? "extrapolated" : "interpolated")
    }

    private landGuesses() {
        const m = this.mirror
        for (const [id, p] of this.predictions) {
            if (!p.landed && m.time >= p.bomb.lands) {
                p.landed = true
                const k = m.bombs.indexOf(p.bomb)
                if (k >= 0) m.bombs.splice(k, 1)
                const tiles = m.province.tilesWithin(p.bomb.x, p.bomb.y, m.tuning.bombRadius, [])
                p.tiles = this.land(tiles, 1, p.bomb)
            }
            if (m.time - p.bomb.lands > 1.5 + this.link.rtt() / 1000) {
                this.predictions.delete(id)
                const k = m.bombs.indexOf(p.bomb)
                if (k >= 0) m.bombs.splice(k, 1)
                this.set(p.tiles.map((t) => [t, this.serverOwner[t]]))
            }
        }
    }

    private burstShells() {
        const m = this.mirror
        const kept: Shell[] = []
        for (const s of m.shells) {
            if (m.time >= s.bursts) this.handlers.shellBurst(s)
            else kept.push(s)
        }
        m.shells = kept
    }

    private aimForts() {
        const m = this.mirror
        for (const fort of m.forts) {
            const holder = m.holderOf(fort)
            let best = AA_RANGE
            for (const p of m.planes) {
                if (!p.alive || p.faction === holder) continue
                const d = Math.hypot(p.x - fort.x, p.y - fort.y)
                if (d < best) {
                    best = d
                    fort.aim = Math.atan2(p.y - fort.y, p.x - fort.x)
                }
            }
        }
    }

    private sweep() {
        this.sweepAt = performance.now() + 1000
        if (this.predictions.size > 0 || this.queue.length > 0) return
        const changes: [number, number][] = []
        const owner = this.mirror.owner
        for (let i = 0; i < owner.length; i++) if (owner[i] !== this.serverOwner[i]) changes.push([i, this.serverOwner[i]])
        if (changes.length > 0) this.set(changes)
    }

    private steerSureHits() {
        const m = this.mirror
        const me = m.player
        if (this.sureHits.size === 0 || (!me.alive && m.time - me.downAt > BULLET_LIFE)) return
        const kept: Bullet[] = []
        for (const b of m.bullets) {
            if (b.owner === 0 || !this.sureHits.has(b.id)) {
                kept.push(b)
                continue
            }
            if (Math.hypot(me.x - b.x, me.y - b.y) <= PLANE_RADIUS) {
                this.shownBullet(b, me)
                continue
            }
            const speed = Math.hypot(b.vx, b.vy)
            const dir = Math.atan2(me.y - b.y, me.x - b.x)
            b.vx = Math.cos(dir) * speed
            b.vy = Math.sin(dir) * speed
            b.until = Math.max(b.until, m.time + TICK)
            kept.push(b)
        }
        m.bullets = kept
    }

    private shownBullet(b: Bullet, hit: Plane | undefined) {
        if (b.owner !== 0) this.sureHits.delete(b.id)
        const m = this.mirror
        const owner = this.seats[b.owner]
        const shielded = hit !== undefined && m.time < (hit === m.player && !this.watching ? this.base?.shieldUntil ?? 0 : hit.shieldUntil)
        this.log.shown[`${owner}:${b.id}`] = shielded ? 2 : hit ? 1 : 0
        if (shielded) {
            hit.shieldHitAt = m.time
            return
        }
        if (hit && b.owner === 0) {
            this.shownHitAt = m.time
            hit.hitAt = m.time
            this.handlers.hit(hit, 0)
        }
    }

    private record() {
        const m = this.mirror
        const me = m.player, other = m.planes[1] ?? me
        if (this.log.frames.length > 60 * 200) this.log.frames.splice(0, 60 * 20)
        this.log.frames.push([performance.timeOrigin + performance.now(), round2(other.x), round2(other.y), other.alive ? 1 : 0,
            round2(me.x), round2(me.y), me.alive ? 1 : 0, round2(m.time), Math.round(this.delay * 1000), round2(Math.hypot(this.err.x, this.err.y))])
    }

    newestTick(): number {
        return this.snaps.length > 0 ? this.snaps[this.snaps.length - 1].time : -Infinity
    }

    stats() {
        return {seconds: (performance.now() - this.started) / 1000, rtt: this.link.rtt(), delay: this.delay, ack: this.ack, seq: this.seq}
    }
}

function round2(v: number): number {
    return Math.round(v * 100) / 100
}

function clonePlane(p: Plane): Plane {
    return {...p, padReady: p.padReady.slice()}
}

const FIELDS = ["x", "y", "heading", "want", "turn", "clock", "alive", "hp", "bombs", "reload", "loopAt", "loopFrom", "loopTo",
    "loopReadyAt", "boostUntil", "shieldUntil", "respawnAt", "downAt", "comebackX", "comebackY", "kills", "deaths",
    "repairing", "cmd", "gunAt"] as const

function assignPlane(plane: Plane, s: PlaneState) {
    for (const key of FIELDS) (plane as Record<string, unknown>)[key] = s[key]
    plane.padReady = s.padReady.slice()
}
