import type {Pilot, Rules} from "./live.ts"
import type {Drawn} from "../netStats.ts"
import type {Province} from "./province.ts"
import {type Player, slide, turned, wrap} from "./sim.ts"

export const TICK = 1 / 30
const SUBSTEP = 0.1
const SMOOTH_SECONDS = 0.12
const EXTRAPOLATE = 0.25
const HOLD_SPEED = 0.5
const TELEPORT = 2
const CATCH_UP_SPEED = 1.5
const WALL_SPEED = 1.1
const SNAPSHOTS = 90

type Body = Pick<Pilot, "x" | "y" | "heading" | "want" | "tile" | "side" | "alive">
type Snapshot = Body & {time: number, trail: number[], trailLength: number, from: number, cmd: number, lead: number}

function snapshot(p: Pilot, time: number, cmd = 0, lead = 0): Snapshot {
    return {...p, time, trailLength: p.trail.length, from: p.tile, cmd, lead}
}

export function move(province: Province, rules: Rules, p: Body, dt: number, visit?: (tile: number) => void) {
    const {speed, turnPerSpeed} = rules
    const turn = turnPerSpeed * speed * dt
    const pull = wrap(p.want - p.heading)
    if (Math.abs(pull) <= turn || pull * p.side > 0) p.side = 0
    p.heading = turned(p.heading, p.want, turn)
    const distance = speed * dt
    const steps = Math.max(1, Math.ceil(distance / SUBSTEP))
    const step = distance / steps
    for (let s = 0; s < steps && p.alive; s++) {
        let nx = p.x + Math.cos(p.heading) * step
        let ny = p.y + Math.sin(p.heading) * step
        let tile = province.tileAt(nx, ny)
        if (tile < 0) {
            const best = slide(province, p.x, p.y, p.heading, p.want, step, p.side)
            p.side = best.side
            if (Number.isNaN(best.heading)) {
                p.x = province.xs[p.tile]
                p.y = province.ys[p.tile]
                p.heading = p.heading + Math.PI
            } else {
                p.heading = best.heading
            }
            nx = p.x + Math.cos(p.heading) * step
            ny = p.y + Math.sin(p.heading) * step
            tile = province.tileAt(nx, ny)
            if (tile < 0) continue
        }
        p.x = nx
        p.y = ny
        if (tile === p.tile) continue
        if (visit) visit(tile)
        else p.tile = tile
    }
}

export class Track {
    mode: Drawn = "interpolated"
    private readonly snapshots: Snapshot[] = []
    private readonly error = {x: 0, y: 0, heading: 0}
    private spawnAt = -Infinity
    private drawn = false

    constructor(private readonly province: Province, private readonly rules: Rules) {}

    reset() {
        this.error.x = this.error.y = this.error.heading = 0
        this.drawn = false
    }

    resync() {
        this.snapshots.length = 0
        this.spawnAt = -Infinity
    }

    push(p: Pilot, time: number, cmd: number) {
        const list = this.snapshots
        const last = list.at(-1)
        let lead = 0
        if (!last || last.alive !== p.alive || Math.hypot(p.x - last.x, p.y - last.y) > TELEPORT) {
            list.length = 0
            this.spawnAt = last && !last.alive && p.alive ? time : -Infinity
            this.reset()
        } else if (p.alive && last.time >= 0) {
            const held = cmd === last.cmd && p.x === last.x && p.y === last.y
            const change = Math.min(time - last.time, TICK) * HOLD_SPEED
            lead = held ? Math.min(EXTRAPOLATE, last.lead + change) : Math.max(0, last.lead - change)
        }
        list.push(snapshot(p, time, cmd, lead))
        if (list.length > SNAPSHOTS) list.shift()
    }

    draw(time: number, state: Pilot, own: boolean, previous: Player, ahead: number, dt: number) {
        this.mode = "interpolated"
        const p = !own && this.snapshots.length ? this.sample(time) : snapshot(state, -Infinity)
        if (own && ahead > 0) {
            p.want = previous.want
            move(this.province, this.rules, p, TICK)
            const f = ahead / TICK
            p.x = state.x + (p.x - state.x) * f
            p.y = state.y + (p.y - state.y) * f
            p.heading = state.heading + wrap(p.heading - state.heading) * f
        }
        if (!own && time < this.spawnAt) p.alive = false
        if (this.drawn && previous.alive && p.alive) this.smooth(p, previous, dt)
        else this.reset()
        this.drawn = true
        p.tile = this.province.tileAt(p.x, p.y)
        return p
    }

    private smooth(p: Body, previous: Player, dt: number) {
        const err = this.error
        if (dt === 0) {
            err.x = previous.x - p.x
            err.y = previous.y - p.y
            err.heading = wrap(previous.heading - p.heading)
        }
        const decay = Math.exp(-dt / SMOOTH_SECONDS)
        err.x *= decay
        err.y *= decay
        err.heading *= decay
        p.heading = wrap(p.heading + err.heading)
        p.x += err.x
        p.y += err.y
        const dx = p.x - previous.x, dy = p.y - previous.y
        const distance = Math.hypot(dx, dy)
        const limit = this.rules.speed * dt * (this.province.depth[previous.tile] === 0 ? WALL_SPEED : CATCH_UP_SPEED)
        if (distance > limit) {
            p.x = previous.x + dx * limit / distance
            p.y = previous.y + dy * limit / distance
        }
        if (this.province.tileAt(p.x, p.y) < 0) {
            const heading = Math.atan2(dy, dx)
            const along = {...previous, heading, want: heading, side: 0}
            move(this.province, this.rules, along, Math.min(distance / this.rules.speed, dt))
            p.x = along.x
            p.y = along.y
        }
    }

    private sample(time: number): Snapshot {
        const list = this.snapshots
        let k = list.length - 1
        while (k > 0 && list[k].time > time) k--
        const p = {...list[k]}
        if (!p.alive || time < p.time) return p
        const next = list[k + 1]
        if (next) {
            if (p.lead || next.lead) this.mode = "extrapolated"
            this.project(p, p.lead)
            const b = next.lead ? this.project({...next}, next.lead) : next
            const f = (time - p.time) / (b.time - p.time)
            p.x += (b.x - p.x) * f
            p.y += (b.y - p.y) * f
            p.heading += wrap(b.heading - p.heading) * f
        } else if (p.time >= 0 && (p.lead > 0 || time > p.time)) {
            const ahead = p.lead + time - p.time
            this.mode = ahead > EXTRAPOLATE ? "frozen" : "extrapolated"
            this.project(p, Math.min(EXTRAPOLATE, ahead))
        }
        return p
    }

    private project(p: Snapshot, seconds: number) {
        p.want = p.heading
        for (let left = seconds; left > 1e-8; left -= TICK) {
            move(this.province, this.rules, p, Math.min(TICK, left))
        }
        return p
    }
}
