import type {Province} from "../loop/province.ts"
import {wrap} from "./motion.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type FlagSetup, type Point} from "./types.ts"

type Course = Point & {heading: number}
const STEP = 0.25

function offset(p: Course, q: Point) {
    return (q.y - p.y) * Math.cos(p.heading) - (q.x - p.x) * Math.sin(p.heading)
}

function along(p: Point, angle: number, length: number) {
    return {x: p.x + length * Math.cos(angle), y: p.y + length * Math.sin(angle)}
}

// Estimate the next two seconds of the hook from the visible flight only.
// A short bend in the ribbon hints at a turn. Fade that hint with distance.
// At a shore, prefer the way around it that leaves room for the next turn.
function forecast(f: FlagFrame, field: Province, speed: number): Course[] {
    const {hook, trail} = f
    let heading = f.pilots[f.carrier].heading
    const old = trail[trail.length - 9]
    const bend = old ? wrap(heading - Math.atan2(hook.y - old.y, hook.x - old.x)) : 0
    let turn = Math.max(-0.45, Math.min(0.45, bend * 0.75))
    const path: Course[] = []
    let at = hook
    const step = STEP * speed
    for (let k = 0; k < 8; k++) {
        heading += turn
        turn *= 0.55
        let next = along(at, heading, step)
        const beyond = along(next, heading, step)
        if (field.tileAt(next.x, next.y) < 0 || field.tileAt(beyond.x, beyond.y) < 0) {
            let best = -Infinity, course = heading
            for (let i = -4; i <= 4; i++) {
                const angle = heading + i * 0.42
                const q = along(at, angle, step)
                if (field.tileAt(q.x, q.y) < 0) continue
                const look = along(q, angle, step)
                const clearance = field.tileAt(look.x, look.y)
                const score = (clearance < 0 ? -6 : Math.min(field.depth[clearance], 4)) - Math.abs(i) * 0.7
                if (score > best) {
                    best = score
                    course = angle
                    next = q
                }
            }
            if (best === -Infinity) break
            heading = course
        }
        path.push({...next, heading})
        at = next
    }
    return path
}

// Each country puts one pilot in the wake. Others pick different lines to
// either side, with the wider pilots betting on a later bend. Reassign them
// by position after a steal and once a second so nobody owns a permanent job.
export class Pursuit {
    private readonly groups: number[][]
    private readonly lanes: number[]
    private carrier = -1
    private next = 0
    private path: Course[] = []

    constructor(private readonly field: Province, private readonly setup: FlagSetup) {
        this.groups = setup.teams.map(() => [])
        setup.teamOf.forEach((team, i) => this.groups[team].push(i))
        this.lanes = setup.teamOf.map(() => 0)
    }

    plan(f: FlagFrame, human: number, tick: number, jobs?: number[], slot = 0, reassigned = false) {
        if (f.carrier < 0) return
        const changed = this.carrier !== f.carrier
        if (changed || tick % 5 === 0) this.path = forecast(f, this.field, this.setup.rules.speed)
        if (!changed && !reassigned && tick < this.next) return
        this.next = tick + FLAG_HZ
        this.carrier = f.carrier
        const leader = f.pilots[f.carrier]
        for (const group of this.groups) {
            const members = group.filter(i => i !== f.carrier && (!jobs || jobs[i] === slot))
            let direct = -1, best = Infinity
            for (const i of members) {
                const p = f.pilots[i]
                const dx = f.hook.x - p.x, dy = f.hook.y - p.y
                const turn = Math.abs(wrap(Math.atan2(dy, dx) - p.heading))
                let cost = Math.hypot(dx, dy) + turn * 2 - (p.boosted ? 4 : 0)
                if (p.spinUntil > f.time) cost += 30
                if (!changed && this.lanes[i] === 0) cost -= 2
                // Leave the ribbon to a human already racing along it.
                if (i === human && p.boosted && turn < Math.PI / 2) cost = -Infinity
                if (cost < best) {
                    direct = i
                    best = cost
                }
            }
            if (direct < 0) continue
            this.lanes[direct] = 0
            const wings = members.filter(i => i !== direct)
            const lateral = (i: number) => offset(leader, f.pilots[i])
            wings.sort((a, b) => lateral(a) - lateral(b))
            const left = wings.filter(i => lateral(i) < 0).length
            const split = Math.max(Math.floor(wings.length / 2), Math.min(Math.ceil(wings.length / 2), left))
            wings.forEach((i, k) => { this.lanes[i] = k < split ? k - split : k - split + 1 })
        }
    }

    target(f: FlagFrame, i: number, lead: number): Point | undefined {
        const lane = this.lanes[i]
        if (!lane || i === f.carrier || !this.path.length) return
        const p = f.pilots[i]
        const defending = this.setup.teamOf[i] === this.setup.teamOf[f.carrier]
        const outer = Math.abs(lane) > 1
        // Use the protected part of the flight to fan out. The closest
        // wings commit first. Wider ones wait for a clearer read.
        if (defending) {
            if (!outer && this.threat(f, lane)) return this.path[0]
        } else if (f.safeUntil - f.time <= (outer ? 0 : 0.4)) {
            const meeting = this.meeting(f, p)
            if (meeting) return meeting
        }
        const index = (defending ? 1 : outer ? 6 : 3) + Math.round(lead * 2)
        const q = this.path[Math.min(this.path.length - 1, index)]
        const spread = (defending ? 6 : outer ? 16 : 9) + lead * 4
        for (let d = spread; d >= 1; d -= 2) {
            const flank = along(q, q.heading + Math.sign(lane) * Math.PI / 2, d)
            if (this.field.tileAt(flank.x, flank.y) >= 0) return flank
        }
        return q
    }

    // A defender on a flank can turn back across the cloth when somebody
    // cuts in from that side. The escort in the wake handles tail chasers.
    private threat(f: FlagFrame, lane: number) {
        const {teamOf, rules} = this.setup
        const leader = f.pilots[f.carrier]
        const crossing = this.path[1] ?? this.path[0]
        return f.pilots.some((p, i) => {
            if (p.boosted || p.spinUntil > f.time || teamOf[i] === teamOf[f.carrier]) return false
            if (lane * offset(leader, p) < 2) return false
            const next = along(p, p.heading, rules.speed * 0.5)
            return Math.hypot(next.x - crossing.x, next.y - crossing.y) < 3
        })
    }

    private meeting(f: FlagFrame, p: FlagPilot): Point | undefined {
        const {turnRate, speed, reach} = this.setup.rules
        for (let k = 0; k < this.path.length; k++) {
            const seconds = (k + 1) * STEP
            if (f.time + seconds < f.safeUntil) continue
            const q = this.path[k], dx = q.x - p.x, dy = q.y - p.y
            const turn = Math.abs(wrap(Math.atan2(dy, dx) - p.heading))
            const d = Math.hypot(dx, dy)
            if (d > speed * (seconds - turn / turnRate * 0.6) + reach * 0.6 || d < speed * seconds * 0.55) continue
            // A short line across a bay is not a shortcut for an aircraft.
            if (this.clear(p, q, d)) return q
        }
    }

    private clear(p: Point, q: Point, distance: number) {
        const steps = Math.ceil(distance)
        for (let i = 1; i < steps; i++) {
            const t = i / steps
            if (this.field.tileAt(p.x + (q.x - p.x) * t, p.y + (q.y - p.y) * t) < 0) return false
        }
        return true
    }
}
