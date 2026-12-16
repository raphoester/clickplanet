import type {Province} from "../loop/province.ts"
import {advance, commandPilot, fly, SUBSTEP} from "./motion.ts"
import {FlagBots} from "./bots.ts"
import {Gusts, Supplies} from "./drops.ts"
import {AutoFire, recovering} from "./autoFire.ts"
import {carriedBy, flagsOf} from "./objectives.ts"
import {start} from "./opening.ts"
import {spend} from "./charges.ts"
import {FLAG_HZ, type FlagBonus, type FlagFrame, type FlagPilot, type FlagSetup, type Point, type Ribbon} from "./types.ts"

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

export function follow(province: Province, path: Point[], pilot: FlagPilot): Point {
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
export function onRibbon(p: Point, frame: Ribbon): boolean {
    const {trail, hook, halfWidth} = frame
    for (let i = trail.length - 1; i > 0; i--) {
        const a = trail[i - 1], b = trail[i]
        if (p.x < Math.min(a.x, b.x) - halfWidth || p.x > Math.max(a.x, b.x) + halfWidth ||
            p.y < Math.min(a.y, b.y) - halfWidth || p.y > Math.max(a.y, b.y) + halfWidth) continue
        const dx = b.x - a.x, dy = b.y - a.y
        const length = dx * dx + dy * dy
        if (!length) continue
        const t = Math.max(0, Math.min(1, ((p.x - a.x) * dx + (p.y - a.y) * dy) / length))
        if ((p.x - (a.x + dx * t)) ** 2 + (p.y - (a.y + dy * t)) ** 2 <= halfWidth ** 2) return true
    }
    return trail.length > 0 && (p.x - hook.x) ** 2 + (p.y - hook.y) ** 2 <= halfWidth ** 2
}

export function extend(f: Ribbon, hook: Point) {
    f.hook = hook
    f.streak++
    f.halfWidth = 0.95 + 0.65 * (1 - Math.exp(-f.streak / 450))
    f.trail.push(hook)
    if (f.trail.length > 6 + Math.floor(f.streak * 36 / 100)) f.trail.shift()
    f.trailCount = f.trail.length
}

export function closest({hook, carrier}: Ribbon, pilots: FlagPilot[], time: number, {teamOf, rules}: Pick<FlagSetup, "teamOf" | "rules">, order: number[], reserved: Set<number>) {
    let best = -1, distance = Infinity
    for (const i of order) {
        const p = pilots[i]
        if (p.spinUntil > time + 1e-9 || reserved.has(i) || (carrier >= 0 && teamOf[i] === teamOf[carrier])) continue
        const d = (p.x - hook.x) ** 2 + (p.y - hook.y) ** 2
        if (d <= rules.reach ** 2 + 1e-9 && d < distance - 1e-9) {
            best = i
            distance = d
        }
    }
    return best
}

export class FlagBattle {
    private readonly state: FlagFrame
    private readonly bots: FlagBots
    private readonly flags: Ribbon[]
    private readonly gusts: Gusts[]
    private readonly supplies: Supplies
    private readonly fire: AutoFire
    private readonly paths: Point[][]
    private readonly lottery: number[]
    private readonly order: number[]
    private readonly collided = new Set<number>()
    private readonly reserved = new Set<number>()
    private tick = 0

    constructor(private readonly province: Province, private readonly setup: FlagSetup, private readonly human: number, seed: number) {
        const random = randomFrom(seed)
        this.state = start(province, setup, random)
        this.paths = this.state.pilots.map(({x, y}) => [{x, y}])
        this.lottery = setup.teams.map(random)
        const priority = setup.teamOf.map(random)
        this.order = setup.teamOf.map((_, i) => i).sort((a, b) => priority[a] - priority[b])
        this.flags = flagsOf(this.state)
        this.gusts = this.flags.map((_, i) => new Gusts(province, randomFrom(seed ^ 0x7f4a7c15 ^ i)))
        this.fire = new AutoFire(setup)
        this.supplies = new Supplies(province, randomFrom(seed ^ 0x1b873593))
        this.bots = new FlagBots(province, setup, random)
    }

    frame(): FlagFrame {
        const f = this.state
        // Points are immutable once recorded. Only the list, pilots and scores change in place.
        return {
            ...f, pilots: f.pilots.map(p => ({...p})), scores: f.scores.map(s => ({...s})), trail: f.trail.slice(),
            additional: f.additional?.map(flag => ({...flag, trail: flag.trail.slice()})),
        }
    }

    rank(): number[] {
        const {scores} = this.state
        return scores.map((_, i) => i).sort((a, b) =>
            scores[b].ticks - scores[a].ticks || scores[b].best - scores[a].best ||
            scores[b].interceptions - scores[a].interceptions || this.lottery[a] - this.lottery[b])
    }

    step(want?: number, activate?: FlagBonus): void {
        const f = this.state
        const {rules, teamOf} = this.setup
        if (f.time >= rules.roundSeconds) return
        this.bots.steer(f, this.human, this.tick)
        if (this.human >= 0 && want !== undefined && Number.isFinite(want)) commandPilot(f.pilots[this.human], want, rules)

        if (this.human >= 0 && activate) spend(f.pilots[this.human], activate, f.time)
        const hooks = f.pilots.map((p, i) => {
            fly(this.province, rules, p, !!carriedBy(f, i), f.time, 1 / FLAG_HZ, this.paths[i])
            return follow(this.province, this.paths[i], p)
        })
        f.time = Math.min(++this.tick / FLAG_HZ, rules.roundSeconds)
        // A neutral photo finish precedes collisions. An escort can still
        // block a steal on that same tick. Resolve world effects only once.
        this.reserved.clear()
        for (const flag of this.flags) if (flag.carrier >= 0) this.reserved.add(flag.carrier)
        const flying = this.reserved.size > 0
        for (const flag of this.flags) {
            if (flag.carrier >= 0) extend(flag, hooks[flag.carrier])
            else this.claim(flag, hooks)
        }
        if (flying) {
            this.supplies.update(f, this.tick, this.order)
            this.fire.advance(f, this.tick, (i, dx, dy) => this.knock(i, dx, dy))
        }
        this.contacts()
        for (const flag of this.flags) {
            if (flag.carrier >= 0 && f.time + 1e-9 >= flag.safeUntil) this.claim(flag, hooks)
        }
        this.flags.forEach((flag, i) => {
            if (flag.carrier < 0) return
            this.gusts[i].update(f, this.tick, this.order, flag)
            const score = f.scores[teamOf[flag.carrier]]
            score.ticks++
            score.best = Math.max(score.best, flag.streak)
        })
        this.fire.launch(f, this.tick)
        this.boosts()
    }

    private claim(flag: Ribbon, hooks: Point[]) {
        const next = closest(flag, this.state.pilots, this.state.time, this.setup, this.order, this.reserved)
        if (next < 0) return
        const {pilots, time} = this.state
        const holder = pilots[flag.carrier]
        if ((holder?.shieldUntil ?? 0) > time + 1e-9) {
            holder.shieldUntil = 0
            flag.safeUntil = (this.tick + 0.6 * FLAG_HZ) / FLAG_HZ
            return
        }
        if (holder) pilots[next].steals++
        this.reserved.add(next)
        flag.carrier = next
        flag.safeUntil = (this.tick + this.setup.rules.grace * FLAG_HZ) / FLAG_HZ
        flag.trail.length = flag.streak = 0
        extend(flag, hooks[next])
    }

    private boosts() {
        const f = this.state
        f.pilots.forEach((p, i) => {
            p.boosted = !carriedBy(f, i) && p.spinUntil <= f.time && this.flags.some(flag => onRibbon(p, flag))
        })
    }

    private contacts() {
        const f = this.state
        const {teamOf, rules} = this.setup
        for (let u = 0; u < this.order.length; u++) {
            const i = this.order[u], a = f.pilots[i]
            for (let v = u + 1; v < this.order.length; v++) {
                const j = this.order[v], b = f.pilots[j]
                if (teamOf[i] === teamOf[j]) continue
                const pair = u * this.order.length + v
                const dx = a.x - b.x, dy = a.y - b.y
                // Ghosts do not share a solid contact. If both are still
                // touching on the first solid tick, that is a fresh impact.
                if (dx * dx + dy * dy > CONTACT ** 2 || recovering(a, f.time) || recovering(b, f.time)) {
                    this.collided.delete(pair)
                    continue
                }
                const first = carriedBy(f, i), second = carriedBy(f, j)
                if (first && second) {
                    this.collided.delete(pair)
                    continue
                }
                if (this.collided.has(pair)) continue
                this.collided.add(pair)
                // The hull is armoured. A pilot touching the unlocked hook
                // must still be able to steal even if the two planes overlap.
                const hull = first ?? second
                if (hull && f.time + 1e-9 >= hull.safeUntil) {
                    const thief = first ? b : a
                    if (Math.hypot(thief.x - hull.hook.x, thief.y - hull.hook.y) <= rules.reach) continue
                }
                const angle = dx || dy ? Math.atan2(dy, dx) : a.heading + Math.PI / 2
                const nx = Math.cos(angle), ny = Math.sin(angle)
                if (!first) this.knock(i, nx, ny)
                if (!second) this.knock(j, -nx, -ny)
                if (hull) continue
                if (b.spinUntil > f.time) this.defended(i)
                if (a.spinUntil > f.time) this.defended(j)
            }
        }
    }

    private defended(i: number) {
        const {teamOf} = this.setup
        const team = teamOf[i]
        if (!this.flags.some(flag => teamOf[flag.carrier] === team)) return
        this.state.pilots[i].interceptions++
        this.state.scores[team].interceptions++
    }

    private knock(i: number, dx: number, dy: number) {
        const p = this.state.pilots[i]
        if ((p.shieldUntil ?? 0) > this.state.time + 1e-9) {
            p.shieldUntil = 0
            return
        }
        p.spinUntil = (this.tick + this.setup.rules.spin * FLAG_HZ) / FLAG_HZ
        p.boosted = false
        p.side = 0
        let width = this.state.halfWidth
        for (const flag of this.flags) width = Math.max(width, flag.halfWidth)
        for (let k = 0; k < Math.ceil((width + 1) / SUBSTEP); k++) {
            if (this.province.tileAt(p.x + dx * SUBSTEP, p.y + dy * SUBSTEP) < 0) break
            advance(p, dx * SUBSTEP, dy * SUBSTEP, this.paths[i])
        }
    }
}
