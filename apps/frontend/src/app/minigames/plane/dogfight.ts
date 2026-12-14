import type {Province} from "./province.ts"
import type {Tuning} from "./tuning.ts"

export const BOMB_FALL = 0.5
const BOMB_THROW = 0.3
export const PLANE_RADIUS = 1.27
const PLAYER_HP = 100
const GUN_RANGE = 10.7
const GUN_CONE = 0.42
const BULLET_SPEED = 41
const BULLET_LIFE = 0.32
const BULLET_HOMING = 5.5
export const AA_RANGE = 7.3
export const FLAK = {burst: 3}
const BOUNDS_MARGIN = 6

const LOOP_SECONDS = 0.8
export const LOOP_HEIGHT = 3.2
const LOOP_UP_FROM = 0.1
const LOOP_UP_TO = 0.9
export const PAD_RADIUS = 1.8
const BOOST = 1.6
const BOOST_SECONDS = 2.5
const PAD_SPENT = 6
const PLAYER_GUN_GAP = 0.065

export type Plane = {
    id: number
    faction: number
    player: boolean
    clock: number
    cmd: number
    x: number
    y: number
    heading: number
    want: number
    hp: number
    maxHp: number
    alive: boolean
    respawnAt: number
    shieldUntil: number
    gunAt: number
    bombs: number
    reload: number
    kills: number
    deaths: number
    hitAt: number
    shieldHitAt: number
    turn: number
    repairing: boolean
    comebackX: number
    comebackY: number
    downAt: number
    loopAt: number
    loopFrom: number
    loopTo: number
    loopReadyAt: number
    boostUntil: number
    padReady: number[]
}

export type Pad = {x: number, y: number}

export type Bullet = {x: number, y: number, vx: number, vy: number, until: number, faction: number, owner: number, target: number, id: number}
export type Bomb = {x0: number, y0: number, x: number, y: number, at: number, lands: number, faction: number, owner: number, id: number}
export type Shell = {x0: number, y0: number, x: number, y: number, at: number, bursts: number, faction: number, target: number}
export type Fort = {tile: number, x: number, y: number, capital: boolean, home: number, nextAt: number, aim: number}

export type Events = {
    shot(plane: Plane): void
    hit(plane: Plane, by: number): void
    killed(plane: Plane, by: Plane | undefined): void
    respawned(plane: Plane): void
    bombDropped(bomb: Bomb): void
    bombLanded(bomb: Bomb, changed: number[], previous: number[]): void
    shellFired(shell: Shell): void
    shellBurst(shell: Shell): void
    fortTaken(fort: Fort, from: number): void
    reloaded(plane: Plane): void
    looped(plane: Plane): void
    boosted(plane: Plane, pad: number): void
    bulletDone?(bullet: Bullet, hit: Plane | undefined): void
}

export type Command = {seq: number, steers: number[], loop: boolean, bombs: number, view: number}
export const TICK = 1 / 30
export const TICK_STEPS = 4

export type Layout = {owner: Uint8Array, forts: Fort[], pads: Pad[]}

export class Dogfight {
    readonly planes: Plane[] = []
    bullets: Bullet[] = []
    bombs: Bomb[] = []
    shells: Shell[] = []
    readonly forts: Fort[]
    readonly owner: Uint8Array
    readonly held: number[]
    readonly pads: Pad[]
    time = 0

    // As the server's NewDogfight: a flag per team, faction k + 1 for the team k, 0 for no one's land; and a faction
    // per plane, so that a team has as many planes as pilots. The player's plane is the first.
    constructor(
        readonly province: Province,
        readonly flags: string[],
        factions: number[],
        public tuning: Tuning,
        private readonly events: Events,
        layout: Layout,
    ) {
        this.owner = layout.owner.slice()
        this.held = Array.from({length: flags.length + 1}, () => 0)
        for (let i = 0; i < this.owner.length; i++) this.held[this.owner[i]]++
        this.forts = layout.forts.map((fort) => ({...fort}))
        this.pads = layout.pads
        factions.forEach((faction, k) => {
            this.planes.push({
                id: k, faction, player: k === 0, clock: 0, cmd: 0, x: 0, y: 0, heading: 0, want: 0,
                hp: PLAYER_HP, maxHp: PLAYER_HP, alive: false, respawnAt: 0, shieldUntil: 0, gunAt: 0,
                bombs: tuning.bombs, reload: 0, kills: 0, deaths: 0, hitAt: -10, shieldHitAt: -10, turn: 0, repairing: false,
                comebackX: 0, comebackY: 0, downAt: -10,
                loopAt: -10, loopFrom: 0, loopTo: 0, loopReadyAt: 0, boostUntil: -10, padReady: this.pads.map(() => 0),
            })
        })
    }

    get player(): Plane {
        return this.planes[0]
    }

    tailed(plane: Plane): boolean {
        if (!plane.alive || this.up(plane)) return false
        for (const other of this.enemiesOf(plane)) {
            if (this.up(other)) continue
            const dx = plane.x - other.x, dy = plane.y - other.y
            if (dx * dx + dy * dy > GUN_RANGE * GUN_RANGE) continue
            if (Math.abs(angleDiff(Math.atan2(dy, dx), other.heading)) > 0.6) continue
            if (Math.abs(angleDiff(Math.atan2(-dy, -dx), plane.heading)) > 1.6) return true
        }
        return false
    }

    get antiAirOn(): boolean {
        return this.tuning.antiAir > 0
    }

    holderOf(fort: Fort): number {
        return this.owner[fort.tile]
    }

    planeSpeed(plane: Plane): number {
        return this.tuning.speed * (this.boosting(plane) ? BOOST : 1)
    }

    boosting(plane: Plane): boolean {
        return plane.clock < plane.boostUntil
    }

    clockOf(plane: Plane): number {
        return plane.clock
    }

    loopPhase(plane: Plane): number {
        const k = (plane.clock - plane.loopAt) / LOOP_SECONDS
        return k >= 0 && k < 1 ? k : -1
    }

    looping(plane: Plane): boolean {
        return this.loopPhase(plane) >= 0
    }

    up(plane: Plane): boolean {
        const k = this.loopPhase(plane)
        return k >= LOOP_UP_FROM && k <= LOOP_UP_TO
    }

    loopReady(plane: Plane): boolean {
        return this.tuning.loop && plane.alive && !this.looping(plane) && plane.clock >= plane.loopReadyAt
    }

    loopCharge(plane: Plane): number {
        if (this.looping(plane)) return 0
        const from = plane.loopAt + LOOP_SECONDS
        return Math.max(0, Math.min(1, (plane.clock - from) / Math.max(0.01, plane.loopReadyAt - from)))
    }

    loop(plane: Plane, heading: number): boolean {
        if (!this.loopReady(plane)) return false
        plane.loopAt = plane.clock
        plane.loopFrom = plane.heading
        plane.loopTo = wrap(heading)
        plane.want = plane.loopTo
        plane.loopReadyAt = plane.clock + LOOP_SECONDS + this.tuning.loopRecharge
        this.events.looped(plane)
        return true
    }

    ownerAt(x: number, y: number): number {
        const tile = this.province.tileAt(x, y)
        return tile < 0 ? 0 : this.owner[tile]
    }

    steer(heading: number) {
        this.steerPlane(this.player, heading)
    }

    steerPlane(p: Plane, heading: number) {
        if (this.looping(p)) {
            p.want = heading
            return
        }
        if (Math.abs(angleDiff(heading, p.heading)) > this.tuning.loopAngle * Math.PI / 180 && this.loop(p, heading)) return
        p.want = heading
    }

    command(plane: Plane, c: Command) {
        plane.cmd = c.seq
        for (const heading of c.steers) this.steerPlane(plane, heading)
        if (c.loop && !this.looping(plane)) this.loop(plane, plane.heading + Math.PI)
        for (let k = 0; k < c.bombs; k++) this.dropBomb(plane)
    }

    advance(plane: Plane, dt: number) {
        if (!plane.alive) return
        plane.clock += dt
        this.fly(plane, dt)
        this.boostOver(plane)
    }

    get maxBombs(): number {
        return this.tuning.bombs
    }

    get bombAhead(): number {
        return this.tuning.speed * BOMB_THROW
    }

    dropBomb(plane: Plane): boolean {
        if (!plane.alive || plane.bombs <= 0 || this.looping(plane)) return false
        plane.bombs--
        const ahead = this.bombAhead
        const bomb: Bomb = {
            x0: plane.x, y0: plane.y,
            x: plane.x + Math.cos(plane.heading) * ahead, y: plane.y + Math.sin(plane.heading) * ahead,
            at: this.time, lands: this.time + BOMB_FALL, faction: plane.faction, owner: plane.id, id: plane.cmd,
        }
        this.bombs.push(bomb)
        this.events.bombDropped(bomb)
        return true
    }

    knockout(plane: Plane): number {
        return Math.max(0, Math.min(1, (this.time - plane.downAt) / Math.max(0.01, plane.respawnAt - plane.downAt)))
    }

    private fly(plane: Plane, dt: number) {
        const k = this.loopPhase(plane)
        if (k >= 0) {
            const speed = this.planeSpeed(plane)
            const c = Math.cos(Math.PI * k)
            const from = Math.max(0, c), to = Math.max(0, -c)
            plane.x += (Math.cos(plane.loopFrom) * from + Math.cos(plane.loopTo) * to) * speed * dt
            plane.y += (Math.sin(plane.loopFrom) * from + Math.sin(plane.loopTo) * to) * speed * dt
            plane.heading = k < 0.5 ? plane.loopFrom : plane.loopTo
            if (plane.clock + dt >= plane.loopAt + LOOP_SECONDS) plane.heading = plane.loopTo
            plane.turn = 0
            return
        }
        const {minX, maxX, minY, maxY} = this.province
        let want = plane.want
        if (this.outside(plane)) {
            want = Math.atan2((minY + maxY) / 2 - plane.y, (minX + maxX) / 2 - plane.x)
            plane.want = want
        }
        const rate = this.tuning.turnRate
        const diff = angleDiff(want, plane.heading)
        const turn = Math.max(-rate * dt, Math.min(rate * dt, diff))
        plane.heading = wrap(plane.heading + turn)
        plane.turn = dt > 0 ? turn / dt : 0
        const speed = this.planeSpeed(plane)
        plane.x += Math.cos(plane.heading) * speed * dt
        plane.y += Math.sin(plane.heading) * speed * dt
    }

    outside(plane: Plane): boolean {
        const {minX, maxX, minY, maxY} = this.province
        return plane.x < minX - BOUNDS_MARGIN || plane.x > maxX + BOUNDS_MARGIN || plane.y < minY - BOUNDS_MARGIN || plane.y > maxY + BOUNDS_MARGIN
    }

    private boostOver(plane: Plane) {
        for (let k = 0; k < this.pads.length; k++) {
            if (plane.clock < plane.padReady[k]) continue
            const pad = this.pads[k]
            if ((pad.x - plane.x) ** 2 + (pad.y - plane.y) ** 2 > PAD_RADIUS ** 2) continue
            plane.padReady[k] = plane.clock + PAD_SPENT
            plane.boostUntil = plane.clock + BOOST_SECONDS
            this.events.boosted(plane, k)
        }
    }

    private enemiesOf(plane: Plane): Plane[] {
        return this.planes.filter((other) => other.alive && other.faction !== plane.faction)
    }

    fire(plane: Plane) {
        if (this.time < plane.gunAt || this.looping(plane)) return
        let best: Plane | undefined
        let bestD = GUN_RANGE
        for (const other of this.enemiesOf(plane)) {
            if (this.up(other)) continue
            const dx = other.x - plane.x, dy = other.y - plane.y
            const d = Math.hypot(dx, dy)
            if (d > bestD) continue
            if (Math.abs(angleDiff(Math.atan2(dy, dx), plane.heading)) > GUN_CONE) continue
            best = other
            bestD = d
        }
        if (!best) return
        plane.gunAt = this.time + PLAYER_GUN_GAP
        const aim = Math.atan2(best.y - plane.y, best.x - plane.x)
        const spread = (Math.random() - 0.5) * 0.08
        const dir = plane.heading + angleDiff(aim, plane.heading) * 0.5 + spread
        this.bullets.push({
            x: plane.x + Math.cos(plane.heading) * 1.2, y: plane.y + Math.sin(plane.heading) * 1.2,
            vx: Math.cos(dir) * BULLET_SPEED, vy: Math.sin(dir) * BULLET_SPEED,
            until: this.time + BULLET_LIFE, faction: plane.faction, owner: plane.id, target: best.id, id: plane.cmd,
        })
        this.events.shot(plane)
    }

    moveShots(dt: number) {
        const kept: Bullet[] = []
        for (const b of this.bullets) {
            const target = this.planes[b.target]
            if (target?.alive) {
                const want = Math.atan2(target.y - b.y, target.x - b.x)
                const now = Math.atan2(b.vy, b.vx)
                const turn = Math.max(-BULLET_HOMING * dt, Math.min(BULLET_HOMING * dt, angleDiff(want, now)))
                b.vx = Math.cos(now + turn) * BULLET_SPEED
                b.vy = Math.sin(now + turn) * BULLET_SPEED
            }
            b.x += b.vx * dt
            b.y += b.vy * dt
            let spent = this.time >= b.until
            let hit: Plane | undefined
            if (!spent) {
                for (const plane of this.planes) {
                    if (plane.faction === b.faction || !plane.alive || this.up(plane)) continue
                    if ((plane.x - b.x) ** 2 + (plane.y - b.y) ** 2 > PLANE_RADIUS ** 2) continue
                    spent = true
                    hit = plane
                    break
                }
            }
            if (spent) this.events.bulletDone?.(b, hit)
            else kept.push(b)
        }
        this.bullets = kept
    }
}

export function wrap(a: number): number {
    while (a > Math.PI) a -= 2 * Math.PI
    while (a < -Math.PI) a += 2 * Math.PI
    return a
}

export function angleDiff(to: number, from: number): number {
    return wrap(to - from)
}
