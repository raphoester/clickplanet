import type {Province} from "../loop/province.ts"
import {FlagBots} from "./bots.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type FlagRules, type FlagSetup, type Point} from "./types.ts"

const HOOK_GAP = 1.55
const CONTACT = 1.65

function randomFrom(seed: number) {
    return () => {
        seed = (seed + 0x6d2b79f5) | 0
        let n = Math.imul(seed ^ seed >>> 15, 1 | seed)
        n ^= n + Math.imul(n ^ n >>> 7, 61 | n)
        return ((n ^ n >>> 14) >>> 0) / 4294967296
    }
}

function start(province: Province, setup: FlagSetup, random: () => number): FlagFrame {
    const {count, xs, ys, depth} = province
    const x = xs.reduce((sum, v) => sum + v, 0) / count
    const y = ys.reduce((sum, v) => sum + v, 0) / count
    // The centroid can fall in a bay. Prefer nearby land with room for an unobstructed opening race.
    const radius = Math.min(21, Math.sqrt(count) * 0.29)
    let centre = 0, cost = Infinity
    for (let i = 0; i < count; i++) {
        const d = province.distance(i, x, y) + 2.5 * Math.max(0, radius - depth[i])
        if (d < cost) {
            cost = d
            centre = i
        }
    }
    const hook = {x: xs[centre], y: ys[centre]}
    // At depth d the nearest missing hex centre is at least (d + 1) × √3/2 away.
    const distance = Math.min(radius, depth[centre] * 0.8 + 0.25)
    const rotation = random() * 2 * Math.PI
    const pilots = setup.teamOf.map((_, i) => {
        const angle = rotation + i * 2 * Math.PI / setup.teamOf.length
        const x = hook.x + distance * Math.cos(angle), y = hook.y + distance * Math.sin(angle)
        const heading = Math.atan2(hook.y - y, hook.x - x)
        return {x, y, heading, want: heading, boosted: false, spinUntil: 0, interceptions: 0, steals: 0}
    })
    return {
        time: 0, pilots, carrier: -1, hook, safeUntil: 0, streak: 0, halfWidth: 0.95, trail: [], trailCount: 0,
        scores: setup.teams.map(() => ({ticks: 0, best: 0, interceptions: 0})),
    }
}

function wrap(angle: number) {
    return Math.atan2(Math.sin(angle), Math.cos(angle))
}

export function movePilot(province: Province, pilot: FlagPilot, rules: FlagRules, dt: number): void {
    // Ease off steering into the wall until the plane has cleared the corner.
    const outside = province.tileAt(pilot.x + 4 * Math.cos(pilot.want), pilot.y + 4 * Math.sin(pilot.want)) < 0
    const turn = rules.turnRate * dt * (outside ? 0.25 : 1)
    pilot.heading = wrap(pilot.heading + Math.max(-turn, Math.min(turn, wrap(pilot.want - pilot.heading))))
    fly(province, pilot, rules.speed * dt * (pilot.boosted ? rules.boost : 1))
}

function fly(province: Province, p: FlagPilot, distance: number) {
    const steps = Math.max(1, Math.ceil(distance / 0.2))
    const step = distance / steps
    for (let i = 0; i < steps; i++) {
        let x = p.x + step * Math.cos(p.heading), y = p.y + step * Math.sin(p.heading)
        if (province.tileAt(x, y) < 0) {
            // Keep sliding in the direction of travel. Look past the next hex so a
            // jagged coast doesn't turn the plane back into the same corner.
            let best = Infinity, heading = p.heading
            for (let k = 1; k <= 12 && k < best; k++) {
                for (const sign of [-1, 1]) {
                    const angle = p.heading + sign * k * Math.PI / 12
                    const dx = Math.cos(angle), dy = Math.sin(angle)
                    if (province.tileAt(p.x + dx * step, p.y + dy * step) < 0) continue
                    const cost = k + (province.tileAt(p.x + dx * 1.4, p.y + dy * 1.4) < 0 ? 5 : 0)
                    if (cost >= best) continue
                    best = cost
                    x = p.x + step * dx
                    y = p.y + step * dy
                    heading = angle
                }
            }
            if (!Number.isFinite(best)) return
            p.heading = wrap(heading)
        }
        p.x = x
        p.y = y
    }
}

// Keep just enough flight history for a steal, including the approach at boosted speed.
function follow(province: Province, path: Point[], pilot: FlagPilot): Point {
    if (path[0].x !== pilot.x || path[0].y !== pilot.y) path.unshift({x: pilot.x, y: pilot.y})
    let left = HOOK_GAP
    for (let i = 1; i < path.length; i++) {
        const a = path[i - 1], b = path[i]
        const d = Math.hypot(b.x - a.x, b.y - a.y)
        if (d >= left) {
            path.length = i + 1
            const x = a.x + (b.x - a.x) * left / d, y = a.y + (b.y - a.y) * left / d
            return province.tileAt(x, y) >= 0 ? {x, y} : b
        }
        left -= d
    }
    return path[path.length - 1]
}

// Return the segment under the plane, including the round end caps.
function ribbonAt(p: Point, frame: FlagFrame): number {
    const {trail, halfWidth} = frame
    for (let i = trail.length - 1; i >= 0; i--) {
        const a = trail[i], b = trail[i - 1] ?? a
        const dx = b.x - a.x, dy = b.y - a.y
        const x = p.x - a.x, y = p.y - a.y
        const t = Math.max(0, Math.min(1, (x * dx + y * dy) / (dx * dx + dy * dy || 1)))
        if ((x - dx * t) ** 2 + (y - dy * t) ** 2 <= halfWidth ** 2) return i
    }
    return -1
}

export class FlagBattle {
    private readonly state: FlagFrame
    private readonly bots: FlagBots
    private readonly paths: Point[][]
    private readonly lottery: number[]
    private readonly order: number[]
    private tick = 0

    constructor(private readonly province: Province, private readonly setup: FlagSetup, private readonly human: number, seed: number) {
        const random = randomFrom(seed)
        this.state = start(province, setup, random)
        this.paths = this.state.pilots.map(({x, y}) => [{x, y}])
        this.lottery = setup.teams.map(random)
        const priority = setup.teamOf.map(random)
        this.order = setup.teamOf.map((_, i) => i).sort((a, b) => priority[a] - priority[b])
        this.bots = new FlagBots(province, setup, random)
    }

    frame(): FlagFrame {
        const f = this.state
        // Points are immutable once recorded. Only the list, pilots and scores change in place.
        return {...f, pilots: f.pilots.map(p => ({...p})), scores: f.scores.map(s => ({...s})), trail: f.trail.slice()}
    }

    rank(): number[] {
        const {scores} = this.state
        return scores.map((_, i) => i).sort((a, b) =>
            scores[b].ticks - scores[a].ticks || scores[b].best - scores[a].best ||
            scores[b].interceptions - scores[a].interceptions || this.lottery[a] - this.lottery[b])
    }

    step(want?: number): void {
        const f = this.state
        const {rules, teamOf} = this.setup
        if (f.time >= rules.roundSeconds) return
        this.bots.steer(f, this.human, this.tick)
        if (this.human >= 0 && want !== undefined && Number.isFinite(want)) f.pilots[this.human].want = want

        const hooks = f.pilots.map((p, i) => {
            if (p.spinUntil > f.time) {
                const remaining = (p.spinUntil - f.time) / rules.spin
                fly(this.province, p, 0.8 * rules.speed * remaining ** 2 / FLAG_HZ)
            } else {
                movePilot(this.province, p, rules, 1 / FLAG_HZ)
            }
            return follow(this.province, this.paths[i], p)
        })
        f.time = Math.min(++this.tick / FLAG_HZ, rules.roundSeconds)
        if (f.carrier >= 0) {
            this.extend(hooks[f.carrier])
            this.contacts()
        }
        if (f.time >= f.safeUntil) {
            const next = this.pickup()
            if (next >= 0) {
                if (f.carrier >= 0) f.pilots[next].steals++
                f.carrier = next
                f.safeUntil = (this.tick + rules.grace * FLAG_HZ) / FLAG_HZ
                f.trail.length = f.streak = 0
                this.extend(hooks[next])
                this.boosts()
            }
        }
        if (f.carrier >= 0) {
            const score = f.scores[teamOf[f.carrier]]
            score.ticks++
            score.best = Math.max(score.best, f.streak)
        }
    }

    private pickup(): number {
        const {pilots, hook, time, carrier} = this.state
        const {teamOf, rules} = this.setup
        let best = -1, distance = Infinity
        for (const i of this.order) {
            const p = pilots[i]
            if (p.spinUntil > time || (carrier >= 0 && teamOf[i] === teamOf[carrier])) continue
            const d = Math.hypot(p.x - hook.x, p.y - hook.y)
            if (d <= rules.reach && d < distance - 1e-9) {
                best = i
                distance = d
            }
        }
        return best
    }

    private extend(hook: Point) {
        const f = this.state
        f.hook = hook
        f.streak++
        f.halfWidth = 0.95 + 0.65 * (1 - Math.exp(-f.streak / 450))
        f.trail.push(hook)
        if (f.trail.length > 6 + Math.floor(f.streak * 0.36)) f.trail.shift()
        f.trailCount = f.trail.length
    }

    private boosts(): number[] {
        const f = this.state
        return f.pilots.map((p, i) => {
            const segment = i !== f.carrier && p.spinUntil <= f.time ? ribbonAt(p, f) : -1
            p.boosted = segment >= 0
            return segment
        })
    }

    private contacts() {
        const f = this.state
        const {teamOf, rules} = this.setup
        const holding = teamOf[f.carrier]
        const segments = this.boosts()
        for (const i of this.order) {
            const a = f.pilots[i]
            if (!a.boosted) continue
            for (const j of this.order) {
                const b = f.pilots[j]
                if (teamOf[i] === teamOf[j] || !b.boosted || (a.x - b.x) ** 2 + (a.y - b.y) ** 2 > CONTACT ** 2) continue
                const k = segments[i], end = f.trail[k], prev = f.trail[k - 1]
                const along = prev ? Math.atan2(end.y - prev.y, end.x - prev.x) : f.pilots[f.carrier].heading
                const nx = -Math.sin(along), ny = Math.cos(along)
                const side = (a.x - b.x) * nx + (a.y - b.y) * ny >= 0 ? 1 : -1
                a.heading = wrap(along + side * Math.PI / 2)
                b.heading = wrap(along - side * Math.PI / 2)
                a.spinUntil = b.spinUntil = (this.tick + rules.spin * FLAG_HZ) / FLAG_HZ
                a.boosted = b.boosted = false
                if (teamOf[i] === holding || teamOf[j] === holding) {
                    const defender = teamOf[i] === holding ? a : b
                    defender.interceptions++
                    f.scores[holding].interceptions++
                }
                break
            }
        }
    }
}
