import type {Province} from "../loop/province.ts"
import {advance, commandPilot, flightRules, movePilot, SUBSTEP, wrap} from "./motion.ts"
import {FlagBots} from "./bots.ts"
import {Gusts, Supplies} from "./drops.ts"
import {AutoFire, recovering} from "./autoFire.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type FlagSetup, type Point} from "./types.ts"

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
        return {x, y, heading, want: heading, boosted: false, spinUntil: 0, interceptions: 0, steals: 0, side: 0}
    })
    return {
        time: 0, pilots, carrier: -1, hook, safeUntil: 0, streak: 0, halfWidth: 0.95, trail: [], trailCount: 0,
        scores: setup.teams.map(() => ({ticks: 0, best: 0, interceptions: 0})),
    }
}

function follow(province: Province, path: Point[], pilot: FlagPilot): Point {
    let a: Point = {x: pilot.x, y: pilot.y}
    let left = HOOK_GAP
    for (const b of path) {
        const d = Math.hypot(b.x - a.x, b.y - a.y)
        if (d >= left) {
            const x = a.x + (b.x - a.x) * left / d, y = a.y + (b.y - a.y) * left / d
            return province.tileAt(x, y) >= 0 ? {x, y} : a
        }
        left -= d
        a = b
    }
    return a
}

// Include the round end caps.
function onRibbon(p: Point, frame: FlagFrame): boolean {
    const {trail, halfWidth} = frame
    for (let i = trail.length - 1; i >= 0; i--) {
        const a = trail[i], b = trail[i - 1] ?? a
        const dx = b.x - a.x, dy = b.y - a.y
        const x = p.x - a.x, y = p.y - a.y
        const t = Math.max(0, Math.min(1, (x * dx + y * dy) / (dx * dx + dy * dy || 1)))
        if ((x - dx * t) ** 2 + (y - dy * t) ** 2 <= halfWidth ** 2) return true
    }
    return false
}

export class FlagBattle {
    private readonly state: FlagFrame
    private readonly bots: FlagBots
    private readonly gusts: Gusts
    private readonly supplies: Supplies
    private readonly fire: AutoFire
    private readonly paths: Point[][]
    private readonly lottery: number[]
    private readonly order: number[]
    private readonly collided = new Set<number>()
    private tick = 0

    constructor(private readonly province: Province, private readonly setup: FlagSetup, private readonly human: number, seed: number) {
        const random = randomFrom(seed)
        this.state = start(province, setup, random)
        this.paths = this.state.pilots.map(({x, y}) => [{x, y}])
        this.lottery = setup.teams.map(random)
        const priority = setup.teamOf.map(random)
        this.order = setup.teamOf.map((_, i) => i).sort((a, b) => priority[a] - priority[b])
        this.gusts = new Gusts(province, randomFrom(seed ^ 0x7f4a7c15))
        this.fire = new AutoFire(setup)
        this.supplies = new Supplies(province, randomFrom(seed ^ 0x1b873593))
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
        if (this.human >= 0 && want !== undefined && Number.isFinite(want)) commandPilot(f.pilots[this.human], want, rules)

        const hooks = f.pilots.map((p, i) => {
            if (p.spinUntil > f.time) {
                p.heading = wrap(p.heading + 2 * Math.PI / (FLAG_HZ * rules.spin))
            } else {
                const flight = flightRules(rules, i === f.carrier, (p.gustUntil ?? 0) > f.time)
                movePilot(this.province, p, flight, 1 / FLAG_HZ, this.paths[i])
            }
            return follow(this.province, this.paths[i], p)
        })
        f.time = Math.min(++this.tick / FLAG_HZ, rules.roundSeconds)
        // The first pilot to the neutral ring gets it even in a photo finish.
        // In flight, an escort can stop a thief on the very tick of the steal.
        const opening = f.carrier < 0
        if (!opening) {
            this.extend(hooks[f.carrier])
            this.boosts()
            this.supplies.update(f, this.tick, this.order)
            this.fire.advance(f, this.tick, (i, dx, dy) => this.knock(i, dx, dy))
            this.contacts()
        }
        if (f.time >= f.safeUntil) {
            const next = this.pickup()
            const holder = f.pilots[f.carrier]
            if (next >= 0 && (holder?.shieldUntil ?? 0) > f.time) {
                holder.shieldUntil = 0
                f.safeUntil = (this.tick + 0.6 * FLAG_HZ) / FLAG_HZ
            } else if (next >= 0) {
                if (f.carrier >= 0) f.pilots[next].steals++
                f.carrier = next
                f.safeUntil = (this.tick + rules.grace * FLAG_HZ) / FLAG_HZ
                f.trail.length = f.streak = 0
                this.extend(hooks[next])
                this.boosts()
            }
        }
        if (opening) this.contacts()
        if (f.carrier >= 0) {
            this.gusts.update(f, this.tick, this.order)
            this.fire.launch(f, this.tick)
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

    private boosts() {
        const f = this.state
        f.pilots.forEach((p, i) => {
            p.boosted = i !== f.carrier && p.spinUntil <= f.time && onRibbon(p, f)
        })
    }

    private contacts() {
        const f = this.state
        const {teamOf, rules} = this.setup
        const holding = teamOf[f.carrier]
        for (let u = 0; u < this.order.length; u++) {
            const i = this.order[u], a = f.pilots[i]
            for (let v = u + 1; v < this.order.length; v++) {
                const j = this.order[v], b = f.pilots[j]
                if (teamOf[i] === teamOf[j]) continue
                const pair = u * this.order.length + v
                const dx = a.x - b.x, dy = a.y - b.y
                if (dx * dx + dy * dy > CONTACT ** 2) {
                    this.collided.delete(pair)
                    continue
                }
                if (this.collided.has(pair)) continue
                this.collided.add(pair)
                if (recovering(a, f.time) || recovering(b, f.time)) continue
                // The hull is armoured. A pilot touching the unlocked hook
                // must still be able to steal even if the two planes overlap.
                const hull = i === f.carrier || j === f.carrier
                if (hull && f.time >= f.safeUntil) {
                    const thief = i === f.carrier ? b : a
                    if (Math.hypot(thief.x - f.hook.x, thief.y - f.hook.y) <= rules.reach) continue
                }
                const angle = dx || dy ? Math.atan2(dy, dx) : a.heading + Math.PI / 2
                const nx = Math.cos(angle), ny = Math.sin(angle)
                if (i !== f.carrier) this.knock(i, nx, ny)
                if (j !== f.carrier) this.knock(j, -nx, -ny)
                if (hull || (teamOf[i] !== holding && teamOf[j] !== holding)) continue
                const [defender, rival] = teamOf[i] === holding ? [a, b] : [b, a]
                if (rival.spinUntil > f.time) {
                    defender.interceptions++
                    f.scores[holding].interceptions++
                }
            }
        }
    }

    private knock(i: number, dx: number, dy: number) {
        const p = this.state.pilots[i]
        if ((p.shieldUntil ?? 0) > this.state.time) {
            p.shieldUntil = 0
            return
        }
        p.spinUntil = (this.tick + this.setup.rules.spin * FLAG_HZ) / FLAG_HZ
        p.boosted = false
        p.side = 0
        for (let k = 0; k < Math.ceil((this.state.halfWidth + 1) / SUBSTEP); k++) {
            if (this.province.tileAt(p.x + dx * SUBSTEP, p.y + dy * SUBSTEP) < 0) break
            advance(p, dx * SUBSTEP, dy * SUBSTEP, this.paths[i])
        }
    }
}
