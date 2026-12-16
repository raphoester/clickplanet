import type {Province} from "./province.ts"
import type {Knobs, Level} from "./tuning.ts"


const HOME_RADIUS = 5.6
const HOME_DEPTH = [12, 20] as const
const HOME_TRIES = 8
export const RESPAWN_SECONDS = 2
const HUMAN_TURN = 2.33
const DUMMY_TURN = 1.56
const SELF_GRACE = 3
const LOOK_AHEAD = 0.4
const LOOK_STEP = 0.04
const TUNED_SPEED = 3
const SUBSTEP = 0.1
const FILL_SECONDS = 0.45
const FILL_LEAST_SPEED = 14
const LOSS_DELAY = 0.25
const LOSS_SECONDS = 1.3
const LOSS_LEAST_SPEED = 12
const STEAL_WEIGHT = 0.4
const ROUTE_LAND_COST = 2
const FRONT_PULL = 2
export const DANGER_SECONDS = 0.9
const ENCOUNTER_NEAR = 8
const ENCOUNTER_END = 14
const PRESSURE_RANGE = [0.25, 2.5] as const
const PACE_REACH = [0.4, 1.5] as const
const AWAY_BELOW = 0.9
const AWAY_PULL = 4.5
const TOWARD_PULL = 9
const PRESSURE_RISE = 2
const CALM_GREED = 0.5
const BEHIND_GREED = 0.5
const OWN_LAND_REACH = 1.6
const OWN_LAND_MARGIN = 1.5
const TURN_COST = 0.12
const HUNT_OWN_TRAIL = 2.2
const HISTORY = 72

type Skill = {late: number, wobble: number, reach: number, margin: number, buffer: number, speed: number, greed: number, care: number, pace: number}
export const SKILLS: Record<Level, Skill> = {
    easy: {late: 0.9, wobble: 0.5, reach: 0.3, margin: 0.5, buffer: 0, speed: 0.72, greed: -0.6, care: 0.5, pace: 25},
    normal: {late: 0.55, wobble: 0.32, reach: 2, margin: 0.9, buffer: 0.45, speed: 0.86, greed: -0.25, care: 0.75, pace: 22},
    hard: {late: 0.25, wobble: 0.15, reach: 3.6, margin: 1.3, buffer: 0.9, speed: 1, greed: 0.1, care: 1, pace: 22},
}

type Mode = "home" | "out" | "side" | "back" | "hunt"

type Brain = {
    mode: Mode
    leg: number
    side: number
    plan: number
    think: number
    linger: number
    away: boolean
    target: {x: number, y: number} | null
    wobble: number
}

export type Player = {
    index: number
    code: string
    human: boolean
    x: number
    y: number
    heading: number
    want: number
    alive: boolean
    respawnAt: number
    tile: number
    trail: number[]
    path: number[]
    home: {x: number, y: number}
    tiles: number
    kills: number
    deaths: number
    brain: Brain | null
}

export type BattleEvent =
    | {kind: "capture", player: number, tiles: number[], at: number[], stolen: number, x: number, y: number}
    | {kind: "cut", killer: number, victim: number, x: number, y: number, path: number[]}
    | {kind: "death", victim: number, killer: number, x: number, y: number, heading: number, path: number[], lost: number[], at: number[], share: number}
    | {kind: "leave", player: number}
    | {kind: "respawn", player: number}

export interface Round {
    readonly players: Player[]
    readonly owner: Uint8Array
    readonly trailOf: Uint8Array
    readonly events: BattleEvent[]
    readonly t: number
    readonly encounters: number
    readonly human: Player
    readonly dangerReach: number
    readonly ended: boolean | undefined
    step(dt: number): void
    shares(): number[]
    threatTo(p: Player): number
    speedOf(p: Player): number
}

export class Battle implements Round {
    readonly owner: Uint8Array
    readonly trailOf: Uint8Array
    readonly players: Player[] = []
    readonly events: BattleEvent[] = []
    t = 0
    pressure = 1
    encounters = 0
    private meeting = false
    private lastEncounter = 0
    private readonly seen: Uint8Array
    private readonly queue: Int32Array
    private readonly visits: Int32Array
    private readonly parent: Int32Array
    private readonly cost: Int32Array
    private readonly buckets: number[][] = Array.from({length: ROUTE_LAND_COST + 1}, () => [])
    private routeStamp = 0
    private readonly near: number[] = []
    private readonly reach: number
    private readonly history: Float32Array
    private readonly historyAt: Float64Array
    private historyHead = 0
    private readonly homeSteps: number[] = []
    private readonly homeStepsAt: number[] = []

    constructor(readonly province: Province, readonly knobs: Knobs, codes: string[], private readonly random: () => number = Math.random) {
        const size = province.count
        this.reach = knobs.speed / TUNED_SPEED
        this.owner = new Uint8Array(size)
        this.trailOf = new Uint8Array(size)
        this.seen = new Uint8Array(size)
        this.queue = new Int32Array(size)
        this.visits = new Int32Array(size)
        this.parent = new Int32Array(size)
        this.cost = new Int32Array(size)
        this.history = new Float32Array(HISTORY * codes.length * 3)
        this.historyAt = new Float64Array(HISTORY).fill(-Infinity)

        const homes = homesOf(province, codes.length, knobs.tilesPerPlayer, this.random)
        const centre = centroidOf(province)
        codes.forEach((code, i) => {
            const home = homes[i]
            const player: Player = {
                index: i + 1, code, human: i === 0,
                x: home.x, y: home.y,
                heading: Math.atan2(centre.y - home.y, centre.x - home.x),
                want: 0, alive: true, respawnAt: 0,
                tile: province.tileAt(home.x, home.y), trail: [], path: [], home,
                tiles: 0, kills: 0, deaths: 0,
                brain: i === 0 ? null : {
                    mode: "home", leg: 0, side: 1, plan: 0, think: 0, linger: 0.4 + this.random() * 0.8, away: false, target: null,
                    wobble: 0,
                },
            }
            player.want = player.heading
            this.players.push(player)
            this.homeSteps.push(0)
            this.homeStepsAt.push(-Infinity)
            this.claimDisk(player, home.x, home.y)
        })
    }

    get skill(): Skill {
        return SKILLS[this.knobs.level] ?? SKILLS.normal
    }

    get human(): Player {
        return this.players[0]
    }

    step(dt: number) {
        this.t += dt
        this.remember()
        for (const p of this.players) {
            if (!p.alive) {
                if (this.t >= p.respawnAt) this.respawn(p)
                continue
            }
            this.advance(p, dt)
        }
        this.keepPace(dt)
    }

    protected advance(p: Player, dt: number) {
        if (p.brain) this.think(p, dt)
        p.heading = turned(p.heading, p.want, (p.human ? HUMAN_TURN : DUMMY_TURN) * this.knobs.speed * dt)
        this.move(p, this.speedOf(p) * dt)
    }

    speedOf(p: Player): number {
        return this.knobs.speed * (p.human ? 1 : this.skill.speed)
    }

    private remember() {
        const n = this.players.length
        this.historyHead = (this.historyHead + 1) % HISTORY
        this.historyAt[this.historyHead] = this.t
        const base = this.historyHead * n * 3
        this.players.forEach((p, i) => {
            this.history[base + i * 3] = p.x
            this.history[base + i * 3 + 1] = p.y
            this.history[base + i * 3 + 2] = p.alive ? 1 : 0
        })
    }

    private sight(q: Player, late: number): {x: number, y: number, alive: boolean} {
        const n = this.players.length
        let slot = this.historyHead
        for (let k = 0; k < HISTORY - 1; k++) {
            const before = (slot - 1 + HISTORY) % HISTORY
            if (this.historyAt[slot] <= this.t - late || this.historyAt[before] === -Infinity) break
            slot = before
        }
        if (this.historyAt[slot] === -Infinity) return {x: q.x, y: q.y, alive: q.alive}
        const at = slot * n * 3 + (q.index - 1) * 3
        return {x: this.history[at], y: this.history[at + 1], alive: this.history[at + 2] === 1 && q.alive}
    }

    nearestRival(): number {
        const human = this.human
        if (!human.alive) return Infinity
        let nearest = Infinity
        for (const q of this.players) {
            if (q === human || !q.alive) continue
            nearest = Math.min(nearest, Math.hypot(q.x - human.x, q.y - human.y))
            for (let k = 0; k < human.path.length; k += 2) nearest = Math.min(nearest, Math.hypot(q.x - human.path[k], q.y - human.path[k + 1]))
        }
        return nearest
    }

    private keepPace(dt: number) {
        const nearest = this.nearestRival()
        if (!this.meeting && nearest < ENCOUNTER_NEAR) {
            this.meeting = true
            this.encounters++
            const gap = this.t - this.lastEncounter
            this.lastEncounter = this.t
            this.pressure *= clamp(Math.exp(1.5 * (gap / this.skill.pace - 1)), 0.5, 2)
        } else if (this.meeting && nearest > ENCOUNTER_END) {
            this.meeting = false
        }
        if (!this.meeting && this.t - this.lastEncounter > this.skill.pace) this.pressure *= Math.exp(dt * PRESSURE_RISE / this.skill.pace)
        this.pressure = clamp(this.pressure, PRESSURE_RANGE[0], PRESSURE_RANGE[1])
    }

    private greedOf(p: Player): number {
        let most = 0
        for (const q of this.players) most = Math.max(most, q.tiles)
        const behind = this.t > 15 && most > 0 ? Math.max(0, (most - p.tiles) / most) : 0
        return clamp(this.knobs.greed + this.skill.greed + this.calm * CALM_GREED + behind * BEHIND_GREED, 0, 1)
    }

    private get calm(): number {
        return Math.max(0, AWAY_BELOW - this.pressure) / AWAY_BELOW
    }

    private get aggression(): number {
        return this.knobs.hunter * this.pressure
    }

    get dangerReach(): number {
        return DANGER_SECONDS * this.knobs.speed
    }

    readonly ended = undefined

    shares(): number[] {
        return this.players.map((p) => p.tiles / this.province.count)
    }

    threatTo(p: Player): number {
        if (p.path.length === 0) return Infinity
        let nearest = Infinity
        for (const q of this.players) {
            if (q === p || !q.alive) continue
            nearest = Math.min(nearest, Math.hypot(q.x - p.x, q.y - p.y))
            for (let k = 0; k < p.path.length; k += 2) {
                nearest = Math.min(nearest, Math.hypot(q.x - p.path[k], q.y - p.path[k + 1]))
            }
        }
        return nearest
    }

    private move(p: Player, distance: number) {
        const steps = Math.max(1, Math.ceil(distance / SUBSTEP))
        const step = distance / steps
        const province = this.province
        for (let s = 0; s < steps && p.alive; s++) {
            let nx = p.x + Math.cos(p.heading) * step
            let ny = p.y + Math.sin(p.heading) * step
            let tile = province.tileAt(nx, ny)
            if (tile < 0) {
                const heading = this.slide(p, step)
                p.heading = heading
                if (p.brain && p.brain.mode !== "back" && p.brain.mode !== "hunt") p.brain.plan = heading
                nx = p.x + Math.cos(heading) * step
                ny = p.y + Math.sin(heading) * step
                tile = province.tileAt(nx, ny)
                if (tile < 0) continue
            }
            p.x = nx
            p.y = ny
            if (tile !== p.tile) this.visit(p, tile, nx, ny)
            if (p.alive && p.trail.length > 0) {
                const n = p.path.length
                if (Math.hypot(p.path[n - 2] - nx, p.path[n - 1] - ny) > 0.25) p.path.push(nx, ny)
            }
        }
    }

    private slide(p: Player, step: number): number {
        const own = (cos: number, sin: number) => p.brain && this.ownTrailBehind(p, this.province.tileAt(p.x + cos * 0.8, p.y + sin * 0.8)) ? 6 : 0
        const best = slideHeading(this.province, p.x, p.y, p.heading, p.want, step, own)
        if (Number.isNaN(best)) {
            p.x = this.province.xs[p.tile]
            p.y = this.province.ys[p.tile]
            return p.heading + Math.PI
        }
        return best
    }

    private visit(p: Player, tile: number, x: number, y: number) {
        const trail = this.trailOf[tile]
        if (trail !== 0) {
            if (trail !== p.index) {
                this.die(this.players[trail - 1], p)
            } else if (p.trail.lastIndexOf(tile) < p.trail.length - SELF_GRACE) {
                this.die(p, p)
                return
            }
        }
        p.tile = tile
        if (this.owner[tile] === p.index) {
            if (p.trail.length > 0) this.capture(p, x, y)
            return
        }
        if (this.trailOf[tile] === p.index) return
        if (p.trail.length === 0) {
            p.path.length = 0
            p.path.push(x - Math.cos(p.heading) * 0.5, y - Math.sin(p.heading) * 0.5, x, y)
            this.events.push({kind: "leave", player: p.index})
        }
        this.trailOf[tile] = p.index
        p.trail.push(tile)
    }

    private capture(p: Player, x: number, y: number) {
        const {count} = this.province
        const owner = this.owner
        const trail = p.trail.slice()
        for (const c of trail) this.trailOf[c] = 0
        const before = trail.map((c) => owner[c])
        for (const c of trail) owner[c] = p.index

        const seen = this.seen
        flood(this.province, (c) => owner[c] === p.index, seen, this.queue)
        trail.forEach((c, i) => owner[c] = before[i])
        const taken: number[] = []
        for (let c = 0; c < count; c++) {
            if (!seen[c] && owner[c] !== p.index) taken.push(c)
        }

        let stolen = 0
        const at = fillTimes(this.province, taken, x, y)
        const enclosed = new Set<number>()
        for (const c of taken) {
            if (owner[c] !== 0 && owner[c] !== p.index) stolen++
            this.setOwner(c, p.index)
            enclosed.add(c)
        }
        p.trail.length = 0
        p.path.length = 0
        this.events.push({kind: "capture", player: p.index, tiles: taken, at, stolen, x, y})

        for (const q of this.players) {
            if (q === p || !q.alive || q.trail.length === 0) continue
            if (enclosed.has(q.tile) || q.trail.some((c) => enclosed.has(c))) this.die(q, p)
        }
    }

    private setOwner(c: number, next: number) {
        const old = this.owner[c]
        if (old === next) return
        this.owner[c] = next
        if (old !== 0) this.players[old - 1].tiles--
        if (next !== 0) this.players[next - 1].tiles++
    }

    private die(victim: Player, killer: Player) {
        if (!victim.alive) return
        const path = victim.path.slice()
        path.push(victim.x, victim.y)
        for (const t of victim.trail) this.trailOf[t] = 0
        victim.trail.length = 0
        victim.path.length = 0
        victim.alive = false
        victim.respawnAt = this.t + RESPAWN_SECONDS
        victim.deaths++
        if (killer !== victim) killer.kills++

        const lost: number[] = []
        const share = victim.tiles / this.province.count
        if (this.knobs.cutCost !== "trail") {
            const {home} = victim
            for (let c = 0; c < this.owner.length; c++) {
                if (this.owner[c] !== victim.index || this.province.distance(c, home.x, home.y) <= HOME_RADIUS) continue
                lost.push(c)
            }
            for (const c of lost) this.setOwner(c, 0)
        }
        const at = lossTimes(this.province, lost, victim.x, victim.y)
        if (killer !== victim) this.events.push({kind: "cut", killer: killer.index, victim: victim.index, x: victim.x, y: victim.y, path})
        this.events.push({
            kind: "death", victim: victim.index, killer: killer.index, x: victim.x, y: victim.y, heading: victim.heading, path, lost, at,
            share: share - victim.tiles / this.province.count,
        })
    }

    private respawn(p: Player) {
        const province = this.province
        let best = -1
        let bestDistance = Infinity
        if (this.knobs.cutCost === "trail") {
            for (let c = 0; c < province.count; c++) {
                if (this.owner[c] !== p.index || this.trailOf[c] !== 0) continue
                const d = province.distance(c, p.home.x, p.home.y)
                if (d < bestDistance) {
                    bestDistance = d
                    best = c
                }
            }
        }
        if (best < 0) {
            this.claimDisk(p, p.home.x, p.home.y)
            best = province.tileAt(p.home.x, p.home.y)
        }
        p.x = province.xs[best]
        p.y = province.ys[best]
        p.tile = best
        const centre = centroidOf(province)
        p.heading = p.want = Math.atan2(centre.y - p.y, centre.x - p.x)
        p.alive = true
        if (p.brain) {
            p.brain.mode = "home"
            p.brain.away = false
            p.brain.linger = 0.3 + this.random() * 0.5
        }
        this.events.push({kind: "respawn", player: p.index})
    }

    private claimDisk(p: Player, x: number, y: number) {
        const tiles: number[] = []
        for (const c of this.province.tilesWithin(x, y, HOME_RADIUS, this.near)) {
            if (this.trailOf[c] !== 0 || this.owner[c] === p.index) continue
            this.setOwner(c, p.index)
            tiles.push(c)
        }
        this.events.push({kind: "capture", player: p.index, tiles, at: tiles.map((c) => this.province.distance(c, x, y) / 30), stolen: 0, x, y})
    }

    private think(p: Player, dt: number) {
        const b = p.brain!
        const skill = this.skill
        const greed = this.greedOf(p)
        const K = this.reach
        b.think -= dt
        const moved = this.speedOf(p) * dt
        if ((b.mode === "out" || b.mode === "side") && p.trail.length > 0) b.leg -= moved
        if (b.mode === "home") b.linger -= dt
        if (b.think > 0) return
        b.think = 0.08 + this.random() * 0.06
        b.wobble = b.wobble * 0.8 + (this.random() - 0.5) * 1.2 * skill.wobble

        const onLand = this.owner[p.tile] === p.index
        if (p.trail.length > 0) b.away = true
        if (p.trail.length === 0) {
            if (b.away && b.mode !== "hunt" && onLand) {
                b.away = false
                b.mode = "home"
                b.linger = 0.15 + this.random() * 0.7 * (1 - greed * 0.6)
            }
            if (b.mode === "home") {
                if (this.huntTarget(p, b)) {
                    b.mode = "hunt"
                } else if (b.linger <= 0) {
                    b.mode = "out"
                    b.plan = this.bestWayOut(p)
                    b.leg = (2 + this.random() * (2 + greed * 7)) * K
                    b.side = this.random() < 0.5 ? 1 : -1
                } else {
                    const ahead = this.province.tileAt(p.x + Math.cos(p.heading) * 0.9 * K, p.y + Math.sin(p.heading) * 0.9 * K)
                    if (ahead < 0 || this.owner[ahead] !== p.index) {
                        p.want = Math.atan2(p.home.y - p.y, p.home.x - p.x) + (this.random() - 0.5) * 1.6
                    }
                    return
                }
            }
        } else if (b.mode === "home") {
            b.mode = "out"
            b.plan = p.heading
            b.leg = (1.5 + this.random() * (1.5 + greed * 4)) * K
        }

        const danger = p.trail.length > 0 && this.inDanger(p, greed)
        if (p.trail.length > 0 && b.mode !== "back" && b.mode !== "hunt") {
            const tooLong = p.trail.length > (6 + greed * 26) * K
            if (tooLong || danger) b.mode = "back"
        }
        if ((b.mode !== "back" || !danger) && this.huntTarget(p, b)) b.mode = "hunt"
        else if (b.mode === "hunt") b.mode = p.trail.length > 0 ? "back" : "home"
        if (b.mode === "out" && b.leg <= 0) {
            b.mode = "side"
            const left = this.groundScore(p, b.plan + Math.PI / 2), right = this.groundScore(p, b.plan - Math.PI / 2)
            b.side = left + this.random() * 2 > right + this.random() * 2 ? 1 : -1
            b.plan += b.side * Math.PI / 2
            b.leg = (2 + this.random() * (1.5 + greed * 6)) * K
        }
        if (b.mode === "side" && b.leg <= 0) b.mode = "back"

        let want = b.plan
        if (b.mode === "back") {
            b.target = this.route(p, ROUTE_LAND_COST).aim
            want = Math.atan2(b.target.y - p.y, b.target.x - p.x)
        } else if (b.mode === "hunt" && b.target) {
            want = Math.atan2(b.target.y - p.y, b.target.x - p.x)
        }
        p.want = this.clearOfOwnTrail(p, want + b.wobble)
    }

    private inDanger(p: Player, greed: number): boolean {
        const skill = this.skill
        const home = this.stepsHome(p) / this.speedOf(p) + skill.buffer * (1.2 - greed * 0.4)
        for (const q of this.players) {
            if (q === p) continue
            const seen = this.sight(q, skill.late)
            if (!seen.alive) continue
            let nearest = Math.hypot(seen.x - p.x, seen.y - p.y)
            for (let k = 0; k < p.path.length; k += 4) nearest = Math.min(nearest, Math.hypot(seen.x - p.path[k], seen.y - p.path[k + 1]))
            if (nearest / this.speedOf(q) < home) return true
        }
        return false
    }

    private bestWayOut(p: Player): number {
        let best = this.random() * Math.PI * 2
        let bestScore = -Infinity
        let front: Player | null = null
        for (const q of this.players) {
            if (q === p || !q.alive) continue
            if (!front || Math.hypot(q.x - p.x, q.y - p.y) < Math.hypot(front.x - p.x, front.y - p.y)) front = q
        }
        const toFront = front ? Math.atan2(front.y - p.y, front.x - p.x) : 0
        const human = this.human
        const away = this.calm * AWAY_PULL - Math.max(0, this.pressure - 1) * TOWARD_PULL
        const toHuman = Math.atan2(human.y - p.y, human.x - p.x)
        for (let k = 0; k < 10; k++) {
            const heading = this.random() * Math.PI * 2
            const lean = front ? FRONT_PULL * this.aggression * Math.cos(heading - toFront) : 0
            const score = this.random() * 3 + this.groundScore(p, heading) + lean - away * Math.cos(heading - toHuman)
            if (score > bestScore) {
                bestScore = score
                best = heading
            }
        }
        return best
    }

    private groundScore(p: Player, heading: number): number {
        let score = 0
        for (let d = 1; d <= 5; d++) {
            const c = this.province.tileAt(p.x + Math.cos(heading) * d * this.reach, p.y + Math.sin(heading) * d * this.reach)
            if (c < 0) return score - 4
            if (this.owner[c] !== p.index) score += this.owner[c] === 0 ? 1 : STEAL_WEIGHT
        }
        return score
    }

    private huntTarget(p: Player, b: Brain): boolean {
        const skill = this.skill
        const hunter = this.knobs.hunter
        b.target = null
        if (hunter <= 0) return false
        const speed = this.speedOf(p)
        const exposed = p.trail.length / speed > HUNT_OWN_TRAIL
        const pace = clamp(this.pressure, PACE_REACH[0], PACE_REACH[1])
        let bestScore = Infinity
        for (const q of this.players) {
            if (q === p || !q.alive || q.trail.length < 2 || !this.sight(q, skill.late).alive) continue
            const home = this.stepsHome(q) / this.speedOf(q)
            const unseen = Math.round(skill.late * this.speedOf(q) / 0.25) * 2
            const end = q.path.length - unseen
            for (let k = 0; k < end; k += 4) {
                const x = q.path[k], y = q.path[k + 1]
                const dx = x - p.x, dy = y - p.y
                const t = Math.hypot(dx, dy) / speed + Math.abs(wrap(Math.atan2(dy, dx) - p.heading)) * TURN_COST
                if (exposed && t > 0.8) continue
                const tile = this.province.tileAt(x, y)
                const own = tile >= 0 && this.owner[tile] === p.index
                if (t > skill.reach * hunter * pace * (own ? OWN_LAND_REACH : 1)) continue
                if (t > (home * skill.margin + 0.3) * (own ? OWN_LAND_MARGIN : 1)) continue
                const score = t - (own ? 0.6 : 0)
                if (score < bestScore) {
                    bestScore = score
                    b.target = {x, y}
                }
            }
        }
        return b.target !== null
    }

    private stepsHome(q: Player): number {
        const i = q.index - 1
        if (this.t - this.homeStepsAt[i] >= 0.1) {
            this.homeSteps[i] = q.trail.length === 0 ? 0 : this.route(q, 1).steps
            this.homeStepsAt[i] = this.t
        }
        return this.homeSteps[i]
    }

    private route(p: Player, landCost: number): {steps: number, aim: {x: number, y: number}} {
        const {first, neighbours, xs, ys} = this.province
        const stamp = ++this.routeStamp
        const visits = this.visits, parent = this.parent, cost = this.cost, buckets = this.buckets
        for (const bucket of buckets) bucket.length = 0
        visits[p.tile] = stamp
        parent[p.tile] = -1
        cost[p.tile] = 0
        buckets[0].push(p.tile)
        let pending = 1
        let goal = -1
        for (let d = 0; pending > 0 && goal < 0; d++) {
            const bucket = buckets[d % buckets.length]
            while (bucket.length > 0) {
                const c = bucket.pop()!
                pending--
                if (cost[c] !== d) continue
                if (this.owner[c] === p.index) {
                    goal = c
                    break
                }
                for (let k = first[c]; k < first[c + 1]; k++) {
                    const next = neighbours[k]
                    if (this.trailOf[next] === p.index) continue
                    const held = this.owner[next]
                    const step = d + (held !== 0 && held !== p.index ? landCost : 1)
                    if (visits[next] === stamp && cost[next] <= step) continue
                    visits[next] = stamp
                    cost[next] = step
                    parent[next] = c
                    buckets[step % buckets.length].push(next)
                    pending++
                }
            }
        }
        if (goal < 0) return {steps: Math.hypot(p.home.x - p.x, p.home.y - p.y), aim: p.home}
        const path: number[] = []
        for (let c = goal; c >= 0; c = parent[c]) path.push(c)
        let aim = path[Math.max(0, path.length - 2)]
        for (let k = Math.max(0, path.length - 5); k < path.length - 2; k++) {
            if (this.clearLine(p, xs[path[k]], ys[path[k]])) {
                aim = path[k]
                break
            }
        }
        return {steps: path.length - 1, aim: {x: xs[aim], y: ys[aim]}}
    }

    private ownTrailBehind(p: Player, c: number): boolean {
        return this.trailOf[c] === p.index && p.trail.lastIndexOf(c) < p.trail.length - SELF_GRACE
    }

    private clearLine(p: Player, x: number, y: number): boolean {
        const n = Math.ceil(Math.hypot(x - p.x, y - p.y) / 0.3)
        for (let i = 1; i <= n; i++) {
            const c = this.province.tileAt(p.x + (x - p.x) * i / n, p.y + (y - p.y) * i / n)
            if (c >= 0 && this.ownTrailBehind(p, c)) return false
        }
        return true
    }

    private clearOfOwnTrail(p: Player, want: number): number {
        const turn = DUMMY_TURN * this.knobs.speed * LOOK_STEP
        const step = this.speedOf(p) * LOOK_STEP
        const blocked = (aim: number) => {
            let x = p.x, y = p.y, heading = p.heading
            for (let t = LOOK_STEP; t <= LOOK_AHEAD * this.skill.care; t += LOOK_STEP) {
                heading += clamp(wrap(aim - heading), -turn, turn)
                x += Math.cos(heading) * step
                y += Math.sin(heading) * step
                const c = this.province.tileAt(x, y)
                if (c >= 0 && this.ownTrailBehind(p, c)) return true
            }
            return false
        }
        if (!blocked(want)) return want
        for (let k = 1; k <= 6; k++) {
            for (const sign of [1, -1]) {
                const heading = want + sign * k * Math.PI / 8
                if (!blocked(heading)) return heading
            }
        }
        return want
    }
}

function homesOf(province: Province, count: number, tilesPerPlayer: number, random: () => number): {x: number, y: number}[] {
    const {depth, xs, ys} = province
    let candidates: number[] = []
    for (let c = 0; c < province.count; c++) if (depth[c] >= HOME_DEPTH[0] && depth[c] <= HOME_DEPTH[1]) candidates.push(c)
    if (candidates.length < count) {
        candidates = []
        for (let c = 0; c < province.count; c++) if (depth[c] >= 2) candidates.push(c)
    }
    const spacing = Math.sqrt(tilesPerPlayer / (Math.sqrt(3) / 2))
    const score = (d: number) => d <= spacing ? d : spacing - (d - spacing) * 0.25
    let best: number[] = []
    let bestScore = -Infinity
    for (let start = 0; start < HOME_TRIES; start++) {
        const chosen = [candidates[Math.floor(random() * candidates.length)]]
        const nearest = candidates.map((c) => Math.hypot(xs[chosen[0]] - xs[c], ys[chosen[0]] - ys[c]))
        while (chosen.length < count) {
            let next = 0
            for (let k = 1; k < candidates.length; k++) if (score(nearest[k]) > score(nearest[next])) next = k
            const c = candidates[next]
            chosen.push(c)
            candidates.forEach((o, k) => nearest[k] = Math.min(nearest[k], Math.hypot(xs[c] - xs[o], ys[c] - ys[o])))
        }
        for (let pass = 0; pass < 3; pass++) {
            chosen.forEach((home, i) => {
                let at = home
                let atScore = -Infinity
                for (const c of candidates) {
                    let worst = Infinity
                    chosen.forEach((o, j) => {
                        if (j !== i) worst = Math.min(worst, score(Math.hypot(xs[o] - xs[c], ys[o] - ys[c])))
                    })
                    if (worst > atScore) {
                        atScore = worst
                        at = c
                    }
                }
                chosen[i] = at
            })
        }
        let worst = Infinity
        for (let i = 0; i < chosen.length; i++) {
            for (let j = i + 1; j < chosen.length; j++) worst = Math.min(worst, score(Math.hypot(xs[chosen[i]] - xs[chosen[j]], ys[chosen[i]] - ys[chosen[j]])))
        }
        if (worst > bestScore) {
            bestScore = worst
            best = chosen
        }
    }
    const room = best.map(() => 0)
    for (let c = 0; c < province.count; c++) {
        let nearest = 0
        best.forEach((home, i) => {
            if (Math.hypot(xs[home] - xs[c], ys[home] - ys[c]) < Math.hypot(xs[best[nearest]] - xs[c], ys[best[nearest]] - ys[c])) nearest = i
        })
        room[nearest]++
    }
    const order = best.map((_, i) => i).sort((a, b) => room[b] - room[a])
    return order.map((i) => ({x: xs[best[i]], y: ys[best[i]]}))
}

export function centroidOf(province: Province): {x: number, y: number} {
    let x = 0, y = 0
    for (let c = 0; c < province.count; c++) {
        x += province.xs[c]
        y += province.ys[c]
    }
    return {x: x / province.count, y: y / province.count}
}

export function turned(heading: number, want: number, turn: number): number {
    return wrap(heading + clamp(wrap(want - heading), -turn, turn))
}

export function slideHeading(
    province: Province, x: number, y: number, heading: number, want: number, step: number,
    extra: (cos: number, sin: number) => number = () => 0,
): number {
    return slide(province, x, y, heading, want, step, 0, extra).heading
}

export function slide(
    province: Province, x: number, y: number, heading: number, want: number, step: number, side: number,
    extra: (cos: number, sin: number) => number = () => 0,
): {heading: number, side: number} {
    let best = NaN
    let bestCost = Infinity
    let bestSide = 0
    const signs = side !== 0 ? [side] : [1, -1]
    for (let k = 1; k <= 24; k++) {
        for (const sign of signs) {
            const next = heading + sign * k * 0.13
            const cos = Math.cos(next), sin = Math.sin(next)
            if (province.tileAt(x + cos * step, y + sin * step) < 0) continue
            if (side !== 0) return {heading: next, side: sign}
            const clear = province.tileAt(x + cos * 1.2, y + sin * 1.2) >= 0
            const cost = Math.abs(wrap(next - want)) + (clear ? 0 : 2) + extra(cos, sin)
            if (cost < bestCost) {
                bestCost = cost
                best = next
                bestSide = sign
            }
        }
    }
    return {heading: best, side: Number.isNaN(best) ? 0 : bestSide}
}

export function flood(province: Province, wall: (tile: number) => boolean, seen: Uint8Array, queue: Int32Array) {
    const {count, first, neighbours, edge} = province
    seen.fill(0)
    let head = 0, tail = 0
    for (let c = 0; c < count; c++) {
        if (edge[c] && !wall(c)) {
            seen[c] = 1
            queue[tail++] = c
        }
    }
    while (head < tail) {
        const c = queue[head++]
        for (let k = first[c]; k < first[c + 1]; k++) {
            const n = neighbours[k]
            if (seen[n] || wall(n)) continue
            seen[n] = 1
            queue[tail++] = n
        }
    }
}

export function fillTimes(province: Province, tiles: number[], x: number, y: number): number[] {
    let far = 0
    for (const c of tiles) far = Math.max(far, province.distance(c, x, y))
    const speed = Math.max(FILL_LEAST_SPEED, far / FILL_SECONDS)
    return tiles.map((c) => province.distance(c, x, y) / speed)
}

export function lossTimes(province: Province, tiles: number[], x: number, y: number): number[] {
    let far = 0
    for (const c of tiles) far = Math.max(far, province.distance(c, x, y))
    const speed = Math.max(LOSS_LEAST_SPEED, far / LOSS_SECONDS)
    return tiles.map((c) => LOSS_DELAY + province.distance(c, x, y) / speed)
}

export function wrap(angle: number): number {
    return Math.atan2(Math.sin(angle), Math.cos(angle))
}

function clamp(value: number, low: number, high: number): number {
    return Math.min(high, Math.max(low, value))
}
