import {angleDiff, type Command, Dogfight, type Events, type Plane, TICK, TICK_STEPS} from "./dogfight.ts"
import {type Link, NetPlay} from "./play.ts"
import type {Province} from "./province.ts"
import {tuningOf} from "./tuning.ts"
import type {PlaneCommand, PlaneMatch, PlaneState, PlaneTick} from "../../../backends/minigames.ts"

export type Lag = {
    oneWayMs: number
    jitterMs: number
    loss: number
    stallEveryMs: number
    stallMs: number
    burstEveryMs: [number, number]
    burstMs: [number, number]
}

export type LagReport = {
    seconds: number
    corrections: {perSecond: number, p95: number, max: number}
    you: {jumps: number, p99: number, max: number}
    rival: {jumps: number, p99: number, max: number, freezes: number, extrapolating: number, errorP95: number}
}

export const LAGS: Record<string, Lag> = {
    "40": {oneWayMs: 20, jitterMs: 30, loss: 0.01, stallEveryMs: 10_000, stallMs: 300, burstEveryMs: [1500, 4000], burstMs: [100, 300]},
    "150": {oneWayMs: 75, jitterMs: 30, loss: 0.01, stallEveryMs: 10_000, stallMs: 300, burstEveryMs: [1500, 4000], burstMs: [100, 300]},
    "250": {oneWayMs: 125, jitterMs: 30, loss: 0.01, stallEveryMs: 10_000, stallMs: 300, burstEveryMs: [1500, 4000], burstMs: [100, 300]},
}

const RULES = {speed: 12, turnRate: 4.4, bombRadius: 4, bombs: 4, reload: 1.5, roundSeconds: 120, loopRecharge: 5, knockout: 6}
const CALLS_APART_MS = 66
const RETRANSMIT_MS = 200
const MAX_HELD = 15
const MAX_GAP = 3
const MAX_DEPTH = 5
const WINDOW = 60
const MAX_QUEUED = 60
const JUMP = 0.15
const EVENTS = ["shot", "hit", "killed", "respawned", "bombDropped", "bombLanded", "shellFired", "shellBurst", "fortTaken", "reloaded", "looped", "boosted"]

type Packet<T> = {at: number, body: T}

class Pipe<T> {
    private readonly packets: Packet<T>[] = []
    private last = 0
    private holdUntil = 0
    private nextBurst: number

    constructor(private readonly lag: Lag, private readonly random: () => number, private readonly bursts: boolean) {
        this.nextBurst = this.span(lag.burstEveryMs)
    }

    private span([a, b]: [number, number]): number {
        return a + (b - a) * this.random()
    }

    push(now: number, body: T) {
        let at = now + this.lag.oneWayMs + (this.random() * 2 - 1) * this.lag.jitterMs
        if (this.random() < this.lag.loss) at += RETRANSMIT_MS + this.lag.oneWayMs * 2
        const stallAt = Math.floor(now / this.lag.stallEveryMs) * this.lag.stallEveryMs + this.lag.stallEveryMs / 2
        if (now >= stallAt && now < stallAt + this.lag.stallMs) at = Math.max(at, stallAt + this.lag.stallMs + this.lag.oneWayMs)
        if (this.bursts) {
            if (now >= this.nextBurst) {
                this.holdUntil = now + this.span(this.lag.burstMs)
                this.nextBurst = now + this.span(this.lag.burstEveryMs)
            }
            if (now < this.holdUntil) at = Math.max(at, this.holdUntil + this.lag.oneWayMs)
        }
        at = Math.max(at, this.last)
        this.last = at
        this.packets.push({at, body})
    }

    due(now: number): T[] {
        const out: T[] = []
        while (this.packets.length > 0 && this.packets[0].at <= now) out.push(this.packets.shift()!.body)
        return out
    }

    next(): number {
        return this.packets.length > 0 ? this.packets[0].at : Infinity
    }
}

type Seat = {queue: Command[], previous: Command | undefined, ack: number, last: number, heard: boolean, run: number, debt: number, depth: number, starved: number, spare: number, windowAt: number}

class Server {
    readonly dogfight: Dogfight
    readonly seat: Seat = {queue: [], previous: undefined, ack: 0, last: 0, heard: false, run: 0, debt: 0, depth: 0, starved: 0, spare: Infinity, windowAt: 0}
    readonly history: {time: number, x: number, y: number}[] = []
    private botTurnAt = 0
    private botLoopAt = 4

    constructor(province: Province, private readonly random: () => number) {
        const quiet = new Proxy({}, {get: () => () => undefined}) as Events
        this.dogfight = new Dogfight(province, ["fr", "de"], [1, 2], tuningOf(RULES), quiet, {owner: new Uint8Array(0), forts: [], pads: []})
        Object.assign(this.dogfight.planes[0], {alive: true, x: -20, y: 0, heading: 0, want: 0})
        Object.assign(this.dogfight.planes[1], {alive: true, x: 20, y: 5, heading: Math.PI, want: Math.PI})
    }

    receive(commands: Command[]) {
        const s = this.seat
        for (const c of commands) {
            if (s.heard && c.seq <= s.last) continue
            if (s.heard && c.seq - s.last - 1 <= MAX_GAP) {
                for (let missing = s.last + 1; missing < c.seq; missing++) this.push({seq: missing, steers: [], loop: false, bombs: 0, view: s.previous?.view ?? 0})
            }
            this.push(c)
            s.previous = c
            s.last = c.seq
            s.heard = true
        }
    }

    private push(c: Command) {
        const s = this.seat
        if (s.queue.length >= MAX_QUEUED) s.queue.shift()
        s.queue.push(c)
    }

    tick(): PlaneTick {
        const d = this.dogfight
        const s = this.seat
        const me = d.planes[0], bot = d.planes[1]
        let frozen = false
        if (++s.windowAt >= WINDOW) {
            if (s.starved >= 2) s.depth = Math.min(MAX_DEPTH, s.depth + 1)
            else if (s.spare >= 2 && s.depth > 0) s.depth--
            s.windowAt = 0
            s.starved = 0
            s.spare = Infinity
        }
        if (s.queue.length === 0) {
            s.starved++
            if (s.run < MAX_HELD) {
                frozen = true
                s.run++
                s.debt++
            }
        } else {
            s.run = 0
            this.apply(me)
            s.spare = Math.min(s.spare, s.queue.length)
            if (s.queue.length > s.depth && (s.debt > 0 || s.queue.length > s.depth + 2)) {
                for (let k = 0; k < TICK_STEPS; k++) d.advance(me, TICK / TICK_STEPS)
                this.apply(me)
                s.debt = Math.max(0, s.debt - 1)
            }
        }
        if (d.time >= this.botTurnAt) {
            bot.want = Math.atan2(-bot.y, -bot.x) + (this.random() * 2 - 1) * 1.6
            this.botTurnAt = d.time + 0.4 + this.random() * 1.2
        }
        if (d.time >= this.botLoopAt) {
            d.command(bot, {seq: 0, steers: [], loop: true, bombs: 0, view: 0})
            this.botLoopAt = d.time + 6 + this.random() * 4
        }
        for (let k = 0; k < TICK_STEPS; k++) {
            if (!frozen) d.advance(me, TICK / TICK_STEPS)
            d.advance(bot, TICK / TICK_STEPS)
        }
        d.time += TICK
        this.history.push({time: d.time, x: bot.x, y: bot.y})
        return {game: "plane", time: d.time, ack: s.ack, planes: d.planes.map(stateOf), events: [], watchers: 0}
    }

    private apply(me: Plane) {
        const c = this.seat.queue.shift()!
        this.dogfight.command(me, c)
        this.seat.ack = c.seq
    }

    truthAt(time: number): {x: number, y: number} | undefined {
        const h = this.history
        let i = h.length - 1
        while (i > 0 && h[i - 1].time > time) i--
        if (i <= 0 || h[i].time < time) return undefined
        const a = h[i - 1], b = h[i]
        const f = (time - a.time) / (b.time - a.time)
        return {x: a.x + (b.x - a.x) * f, y: a.y + (b.y - a.y) * f}
    }
}

function stateOf(p: Plane): PlaneState {
    return {...p, padReady: p.padReady.slice()} as unknown as PlaneState
}

export function seeded(seed: number): () => number {
    let s = seed >>> 0
    return () => {
        s = (s + 0x6D2B79F5) >>> 0
        let t = s
        t = Math.imul(t ^ (t >>> 15), t | 1)
        t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296
    }
}

function quantile(values: number[], q: number): number {
    if (values.length === 0) return 0
    const sorted = values.slice().sort((a, b) => a - b)
    return sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * q))]
}

function round(v: number): number {
    return Math.round(v * 1000) / 1000
}

export function simulate(lag: Lag, {seconds = 60, hz = 60, seed = 1} = {}): LagReport {
    const random = seeded(seed)
    const province = {minX: -40, maxX: 40, minY: -30, maxY: 30, count: 0, xs: [], ys: [], tileAt: () => -1, tilesWithin: () => []} as unknown as Province
    const server = new Server(province, random)
    const up = new Pipe<PlaneCommand[]>(lag, random, false)
    const down = new Pipe<PlaneTick>(lag, random, true)
    const answers = new Pipe<number>(lag, random, false)
    const original = performance.now
    let clock = 0
    performance.now = () => clock
    try {
        let outbox: PlaneCommand[] = []
        let lastCall = -Infinity
        let rtt = lag.oneWayMs * 2
        const link: Link = {send: (c) => outbox.push(c), rtt: () => rtt}
        const match: PlaneMatch = {
            game: "plane", matchId: "sim", board: "sim", provinceId: 0, grid: {} as PlaneMatch["grid"], teams: ["fr", "de"],
            pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], plane: 0, rules: RULES, owners: [], forts: [], pads: [],
            time: 0, heard: 0, watching: false,
        }
        const quiet = Object.fromEntries(EVENTS.map((name) => [name, () => undefined])) as unknown as Events
        const net = new NetPlay(province, match, link, quiet, () => undefined)
        net.playing = true
        const m = net.mirror
        let stick = 0, target = 0, nextTarget = 0.5, nextLoop = 7
        let nextTick = 0
        let frameAt = 0
        const prev = {you: undefined as {x: number, y: number} | undefined, rival: undefined as {x: number, y: number} | undefined, youLoop: false, rivalLoop: false}
        const youExcess: number[] = [], rivalExcess: number[] = [], rivalError: number[] = []
        let freezes = 0, extrapolating = 0, frames = 0, lastFrozen = false
        const sent = new Map<number, number>()
        const end = seconds * 1000
        while (clock < end) {
            const nextFrame = frameAt
            const t = Math.min(nextTick, up.next(), down.next(), answers.next(), nextFrame)
            clock = t
            if (t === nextTick) {
                down.push(clock, server.tick())
                nextTick += TICK * 1000
                continue
            }
            if (t === up.next()) {
                for (const commands of up.due(clock)) {
                    server.receive(commands)
                    const id = commands[commands.length - 1].seq
                    answers.push(clock, id)
                }
                continue
            }
            if (t === answers.next()) {
                for (const id of answers.due(clock)) {
                    const at = sent.get(id)
                    if (at !== undefined) rtt += (clock - at - rtt) * 0.2
                }
                continue
            }
            if (t === down.next()) {
                for (const tick of down.due(clock)) net.receive(tick)
                continue
            }
            const dt = 1 / hz
            frameAt += dt * 1000
            if (clock / 1000 >= nextTarget) {
                target = (random() * 2 - 1) * Math.PI
                nextTarget = clock / 1000 + 0.4 + random() * 1.2
            }
            stick += angleDiff(target, stick) * Math.min(1, dt / 0.1)
            if (m.player.alive) {
                m.steer(stick)
                if (clock / 1000 >= nextLoop) {
                    m.loop(m.player, stick)
                    nextLoop = clock / 1000 + 7 + random() * 4
                }
            }
            net.frame()
            if (outbox.length > 0 && clock - lastCall >= CALLS_APART_MS) {
                up.push(clock, outbox)
                sent.set(outbox[outbox.length - 1].seq, clock)
                outbox = []
                lastCall = clock
            }
            if (clock < 2000) {
                prev.you = undefined
                prev.rival = undefined
                continue
            }
            frames++
            const you = m.player, rival = m.planes[1]
            const step = RULES.speed * dt
            const youLoop = m.looping(you), rivalLoop = m.looping(rival)
            if (prev.you && you.alive && !youLoop && !prev.youLoop) {
                const e = Math.abs(Math.hypot(you.x - prev.you.x, you.y - prev.you.y) - step)
                youExcess.push(e)
            }
            if (prev.rival && rival.alive && !rivalLoop && !prev.rivalLoop) {
                const moved = Math.hypot(rival.x - prev.rival.x, rival.y - prev.rival.y)
                rivalExcess.push(Math.abs(moved - step))
                const frozen = moved < step * 0.3
                if (frozen && !lastFrozen) freezes++
                lastFrozen = frozen
            }
            if (net.newestTick() < m.time) extrapolating++
            const truth = server.truthAt(m.time)
            if (truth) rivalError.push(Math.hypot(rival.x - truth.x, rival.y - truth.y))
            prev.you = {x: you.x, y: you.y}
            prev.rival = {x: rival.x, y: rival.y}
            prev.youLoop = youLoop
            prev.rivalLoop = rivalLoop
        }
        const sizes = net.log.corrections.map((c) => c[1])
        const measured = seconds - 2
        return {
            seconds: measured,
            corrections: {perSecond: round(sizes.length / seconds), p95: round(quantile(sizes, 0.95)), max: round(Math.max(0, ...sizes))},
            you: {jumps: youExcess.filter((e) => e > JUMP).length, p99: round(quantile(youExcess, 0.99)), max: round(Math.max(0, ...youExcess))},
            rival: {
                jumps: rivalExcess.filter((e) => e > JUMP).length, p99: round(quantile(rivalExcess, 0.99)), max: round(Math.max(0, ...rivalExcess)),
                freezes, extrapolating: round(extrapolating / Math.max(1, frames)), errorP95: round(quantile(rivalError, 0.95)),
            },
        }
    } finally {
        performance.now = original
    }
}
