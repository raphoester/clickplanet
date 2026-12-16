import {Pursuit} from "./pursuit.ts"
import {commandPilot, wrap} from "./motion.ts"
import type {Province} from "../loop/province.ts"
import {RECOVERY, type FlagFrame, type FlagPilot, type FlagSetup, type Point} from "./types.ts"

type Brain = {
    next: number
    opening: number
    lead: number
    guard: number
    phase: number
}

function distance(a: Point, b: Point) {
    return Math.hypot(a.x - b.x, a.y - b.y)
}

function toward(a: Point, b: Point) {
    return Math.atan2(b.y - a.y, b.x - a.x)
}

function ahead(p: FlagPilot, tiles: number): Point {
    return {x: p.x + tiles * Math.cos(p.heading), y: p.y + tiles * Math.sin(p.heading)}
}

// Reverse flood from every broad basin, once per map. A pilot in a bay
// can find the way out around a headland even when the centre is across water.
function routesToOpenGround({count, depth, first, neighbours}: Province) {
    const room = Math.min(14, Math.floor(depth.reduce((a, b) => Math.max(a, b), 0) * 0.7))
    const steps = new Int32Array(count).fill(-1)
    const queue = new Int32Array(count)
    let end = 0
    for (let i = 0; i < count; i++) {
        if (depth[i] < room) continue
        steps[i] = 0
        queue[end++] = i
    }
    for (let r = 0; r < end; r++) {
        const i = queue[r]
        for (let k = first[i]; k < first[i + 1]; k++) {
            const j = neighbours[k]
            if (steps[j] >= 0) continue
            steps[j] = steps[i] + 1
            queue[end++] = j
        }
    }
    return steps
}

export class FlagBots {
    private readonly inland: Int32Array
    private readonly brains: Brain[]
    private readonly pursuit?: Pursuit
    private offers: Point[] = []
    private spotted = 0

    constructor(private readonly province: Province, private readonly setup: FlagSetup, private readonly random: () => number) {
        this.inland = routesToOpenGround(province)
        // Keep the direct pursuit of duels and two-on-two practice.
        if (setup.teamOf.length >= 6) this.pursuit = new Pursuit(province, setup)
        this.brains = setup.teamOf.map((team, i) => ({
            next: 0,
            // One direct run per country. Wingmates sweep wide for the first turn.
            opening: setup.teamOf.indexOf(team) === i ? 0 : (random() < 0.5 ? -1 : 1) * (2 + 4 * random()),
            lead: random(),
            guard: Math.round(6 + random() * 14),
            phase: random() * Math.PI * 2,
        }))
    }

    steer(f: FlagFrame, human: number, tick: number) {
        const {teamOf} = this.setup
        // Pilots need time to notice a new supply wave. Use point identity
        // because taking one token leaves the other where it was.
        const token = f.volley ?? f.shields?.[0]
        if (token && !this.offers.includes(token)) {
            this.spotted = f.time + 0.6
            this.offers = f.volley ? [f.volley, ...f.shields ?? []] : f.shields ?? []
        }
        this.pursuit?.plan(f, human, tick)
        this.brains.forEach((brain, i) => {
            const p = f.pilots[i]
            if (i === human || tick < brain.next || p.spinUntil > f.time) return
            // Chasers in a pack commit to a line for five more ticks. That
            // leaves an escort time to intercept before every rival re-aims.
            const chasing = f.carrier >= 0 && teamOf[i] !== teamOf[f.carrier]
            const pack = teamOf.length > this.setup.teams.length
            brain.next = tick + (chasing && pack ? 12 : 7) + Math.floor(this.random() * 9)
            if (f.carrier < 0) {
                commandPilot(p, toward(p, f.hook) + Math.atan2(brain.opening, distance(p, f.hook)), this.setup.rules)
            } else if (i === f.carrier) {
                commandPilot(p, this.escape(f, p, brain), this.setup.rules)
            } else {
                const target = this.detour(f, i) ?? this.pursuit?.target(f, i, brain.lead)
                    ?? (teamOf[i] === teamOf[f.carrier] ? this.defend(f, brain) : this.chase(f, p, brain))
                const drift = 0.2 * Math.sin(brain.phase + f.time * 2) + (this.random() - 0.5) * 0.36
                const want = toward(p, target) + drift
                commandPilot(p, chasing && this.pursuit ? this.dodge(f, i, want) : want, this.setup.rules)
            }
        })
    }

    // A wing can trade its line for a bonus. Leave a close steal alone,
    // and leave each pickup to the best-placed teammate (including a human).
    private detour(f: FlagFrame, i: number): Point | undefined {
        const p = f.pilots[i]
        if ((!f.shields?.length && !f.volley) || f.time < this.spotted || distance(p, f.hook) < 5) return
        const {teamOf} = this.setup
        let target: Point | undefined, best = this.pursuit ? 20 : 12
        for (const drop of this.offers) {
            if (drop !== f.volley && !f.shields?.includes(drop)) continue
            if (((drop === f.volley ? p.fireUntil : p.shieldUntil) ?? 0) > f.time + 1) continue
            const cost = (q: FlagPilot) => distance(q, drop) + Math.abs(wrap(toward(q, drop) - q.heading)) * 3
            const d = cost(p)
            if (d >= best) continue
            if (f.pilots.some((q, j) => j !== i && j !== f.carrier && q.spinUntil <= f.time
                && ((drop === f.volley ? q.fireUntil : q.shieldUntil) ?? 0) <= f.time + 1
                && cost(q) < d - (teamOf[j] === teamOf[i] ? 0 : 3))) continue
            target = drop
            best = d
        }
        return target
    }

    // Look half a second ahead when crossing another country's approach.
    // Yield to a crossing aircraft, but keep the line for a close steal.
    private dodge(f: FlagFrame, i: number, want: number) {
        const p = f.pilots[i], {rules, teamOf} = this.setup
        if (distance(p, f.hook) < 4 || p.spinUntil > f.time - RECOVERY + 0.5) return want
        const speed = rules.speed * (p.boosted ? rules.boost : 1)
        let closest = 0.55, turn = 0
        for (let j = 0; j < f.pilots.length; j++) {
            const q = f.pilots[j]
            if (i === j || teamOf[i] === teamOf[j] || q.spinUntil > f.time - RECOVERY + 0.5) continue
            const dx = q.x - p.x, dy = q.y - p.y
            if (dx * dx + dy * dy > 16 ** 2) continue
            const other = rules.speed * (q.boosted ? rules.boost : 1)
            const vx = speed * Math.cos(want) - other * Math.cos(q.heading)
            const vy = speed * Math.sin(want) - other * Math.sin(q.heading)
            const t = (vx * dx + vy * dy) / (vx * vx + vy * vy || 1)
            if (t <= 0 || t >= closest) continue
            const x = dx - vx * t, y = dy - vy * t
            if (x * x + y * y > 2.4 ** 2) continue
            closest = t
            turn = Math.cos(want) * y - Math.sin(want) * x > 0 ? -0.75 : 0.75
        }
        return want + turn
    }

    private chase(f: FlagFrame, p: FlagPilot, brain: Brain): Point {
        const carrier = f.pilots[f.carrier]
        const d = distance(p, f.hook)
        const grace = Math.max(0, f.safeUntil - f.time)
        // Cut across the turn from the flank. From behind, aim through a
        // reachable stretch of ribbon to make up ground before chasing the hook.
        const lead = Math.min(10, Math.max(d * brain.lead, grace * 7))
        const target = ahead(carrier, lead)
        // Spread the approaches more in a crowded match, leaving room to dodge through.
        const flank = Math.sin(2.1 * f.time + brain.phase) * (0.4 + brain.lead) * Math.sqrt(f.pilots.length)
        target.x -= Math.sin(carrier.heading) * flank
        target.y += Math.cos(carrier.heading) * flank
        const behind = (f.hook.x - p.x) * Math.cos(carrier.heading) + (f.hook.y - p.y) * Math.sin(carrier.heading)
        if (d < 4 || p.boosted || behind < d * 0.4) return target
        const trail = f.trail
        let best = d, entry = -1
        for (let k = trail.length - 1; k >= 0; k -= 3) {
            const cost = distance(p, trail[k]) + distance(trail[k], f.hook) * (0.55 + 0.25 * brain.lead)
            if (cost < best) {
                best = cost
                entry = k
            }
        }
        return entry < 0 ? target : trail[Math.min(trail.length - 1, entry + 7)]
    }

    private defend(f: FlagFrame, brain: Brain): Point {
        const {teamOf} = this.setup
        const {trail, pilots, carrier} = f
        const guard = trail[Math.max(0, trail.length - brain.guard)]
        let target = guard, best = 8
        // Each escort guards a different part of the wake. Meet a chaser
        // heading through that stretch where it will be after our next turn.
        for (let i = 0; i < pilots.length; i++) {
            const q = pilots[i]
            if (teamOf[i] === teamOf[carrier] || q.spinUntil > f.time) continue
            const intercept = ahead(q, q.boosted ? 4 : 2)
            const d = distance(intercept, guard) - (q.boosted ? 3 : 0)
            if (d < best) {
                best = d
                target = intercept
            }
        }
        // Meet the approaching pilot on the cloth. Following their exact
        // position can draw a defender beyond the edge where contact is inert.
        return {x: 0.65 * guard.x + 0.35 * target.x, y: 0.65 * guard.y + 0.35 * target.y}
    }

    private escape(f: FlagFrame, p: FlagPilot, brain: Brain) {
        const {teamOf} = this.setup
        const enemies: Point[] = []
        f.pilots.forEach((q, i) => {
            if (teamOf[i] !== teamOf[f.carrier] && q.spinUntil <= f.time && distance(p, q) < 18) {
                enemies.push(ahead(q, 3))
            }
        })
        const drift = Math.sin(f.time * 2.4 + brain.phase) * 0.45
        let best = -Infinity, want = p.heading
        const field = this.province
        const start = this.inland[field.tileAt(p.x, p.y)]
        const drops = [f.gust, f.volley, ...f.shields ?? []]
        const turns = Array.from({length: 13}, (_, k) => (k - 6) * 0.46)
        for (const drop of drops) {
            if (drop) turns.push(wrap(toward(p, drop) - p.heading))
        }
        // Trace the turn before judging the exit. A tempting bonus near
        // a wall must pay for the space needed to turn after collecting it.
        for (const turn of turns) {
            let x = p.x, y = p.y, heading = p.heading
            let score = -Math.abs(turn - drift) * 1.5 + this.random() * 1.2
            let reward = 0, gap = 10
            for (let step = 1; step <= 16; step++) {
                const gust = (p.gustUntil ?? 0) > f.time + (step - 1) * 0.1
                const limit = this.setup.rules.turnRate * (gust ? 1.6 : 1.25) * 0.1
                const delta = Math.max(-limit, Math.min(limit, p.heading + turn - heading))
                const speed = this.setup.rules.speed * (gust ? 1.55 : 1)
                x += 0.1 * speed * Math.cos(heading + delta / 2)
                y += 0.1 * speed * Math.sin(heading + delta / 2)
                heading += delta
                const tile = field.tileAt(x, y)
                if (tile < 0) {
                    score -= (17 - step) * 1.3
                    break
                }
                const depth = field.depth[tile]
                score += 0.06 * Math.min(depth, 10) - 0.18 * Math.max(0, 5 - depth)
                score += 0.045 * (start - this.inland[tile])
                if (step === 4 || step === 8) {
                    for (const q of enemies) gap = Math.min(gap, Math.hypot(x - q.x, y - q.y))
                }
                if (step % 2 === 0 && depth >= 3) {
                    for (const drop of drops) {
                        if (drop && (drop.x - x) ** 2 + (drop.y - y) ** 2 < 4) {
                            reward = Math.max(reward, drop === f.gust ? 5 : drop === f.volley ? 2 : 3.5)
                        }
                    }
                }
            }
            score += gap * 1.45 + reward
            if (score > best) {
                best = score
                want = p.heading + turn
            }
        }
        return want
    }
}
