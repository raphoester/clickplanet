import {Pursuit} from "./pursuit.ts"
import {commandPilot} from "./motion.ts"
import type {Province} from "../loop/province.ts"
import type {FlagFrame, FlagPilot, FlagSetup, Point} from "./types.ts"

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

export class FlagBots {
    private readonly brains: Brain[]
    private readonly pursuit?: Pursuit

    constructor(private readonly province: Province, private readonly setup: FlagSetup, private readonly random: () => number) {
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
                const target = this.pursuit?.target(f, i, brain.lead)
                    ?? (teamOf[i] === teamOf[f.carrier] ? this.defend(f, brain) : this.chase(f, p, brain))
                const drift = 0.2 * Math.sin(brain.phase + f.time * 2) + (this.random() - 0.5) * 0.36
                commandPilot(p, toward(p, target) + drift, this.setup.rules)
            }
        })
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
        for (let k = -4; k <= 4; k++) {
            const turn = k * 0.48
            const angle = p.heading + turn
            const dx = Math.cos(angle), dy = Math.sin(angle)
            let room = 0
            for (let d = 3; d <= 12; d += 3) {
                const tile = this.province.tileAt(p.x + d * dx, p.y + d * dy)
                if (tile < 0) break
                room += Math.min(1, this.province.depth[tile] * 0.5)
            }
            const future = {x: p.x + 7 * dx, y: p.y + 7 * dy}
            let gap = 10
            for (const q of enemies) gap = Math.min(gap, distance(future, q))
            const score = gap + room * 1.25 - Math.abs(turn - drift) * 1.7 + this.random() * 1.2
            if (score > best) {
                best = score
                want = angle
            }
        }
        return want
    }
}
