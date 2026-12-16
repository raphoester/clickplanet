import {readFileSync} from "node:fs"
import {expect, it, vi} from "vitest"
import {MinigameEvent} from "../../../gen/grpc/minigames/v1/minigames_pb.ts"
import type {FlagMatch, FlagTick} from "../../../backends/minigames.ts"
import {eventOf} from "../../../backends/minigamesBackend.ts"
import {type Province, provinceOfGrid} from "../loop/province.ts"
import {netStats, percentile} from "../netStats.ts"
import {spend} from "./charges.ts"
import {Flight, nextFrame} from "./flight.ts"
import {commandPilot, fly, wrap} from "./motion.ts"
import {RIVAL_LIMIT} from "./projection.ts"
import {MAX_PENDING} from "./replay.ts"
import {extend, onRibbon} from "./sim.ts"
import {FLAG_HZ, type FlagFrame, type FlagBonus, type FlagPilot, type Point, type Ribbon} from "./types.ts"

type Command = {Seq: number, Want: number, Activate: number}
type Trace = {
    Start: string
    Ticks: {Wire: string, Ack: number[], Arrival: number[], Sent: number[], Played: (Command[] | null)[]}[]
    Commands: Command[][]
}
const kinds: (FlagBonus | undefined)[] = [undefined, "gust", "shield", "fire"]
const tracePath = process.env.FLAG_CHASE_TRACE
const crossings = new WeakSet<Point>()

vi.mock("./sim.ts", async importOriginal => {
    const sim = await importOriginal<typeof import("./sim.ts")>()
    return {
        ...sim,
        onRibbon(p: Point, ribbon: Ribbon) {
            const on = sim.onRibbon(p, ribbon)
            if (on) crossings.add(p)
            return on
        },
    }
})

function decode(wire: string) {
    return eventOf(MinigameEvent.fromBinary(Buffer.from(wire, "base64")))
}

function verifyMovement(province: Province, match: FlagMatch, trace: Trace, ticks: FlagTick[]) {
    let frame: FlagFrame = {...match.state, time: match.time, trail: match.trail}
    const used = new Set<FlagBonus>()
    let error = 0, slides = 0, boosts = 0, gusts = 0, doubles = 0, holds = 0, skipped = 0
    const ack = frame.pilots.map(() => match.heard)
    for (const [k, tick] of ticks.entries()) {
        const next = nextFrame(frame, tick)
        if (next.carrier >= 0) {
            const ribbon = {...frame, trail: frame.trail.slice()}
            if (next.carrier !== frame.carrier) ribbon.streak = ribbon.trail.length = 0
            extend(ribbon, next.hook)
            if (ribbon.trail.length !== next.trailCount || Math.abs(ribbon.halfWidth - next.halfWidth) > 1e-9) {
                throw Error(`ribbon at tick ${k + 1}`)
            }
        }
        frame.pilots.forEach((source, i) => {
            const p = {...source}, actual = next.pilots[i]
            const commands = trace.Ticks[k].Played[i] ?? []
            if (!commands.length) holds++
            if (commands.length === 2) doubles++
            for (const c of commands) {
                if (c.Seq) {
                    if (c.Seq <= ack[i]) throw Error(`repeated input at tick ${k + 1} for ${i}`)
                    skipped += c.Seq - ack[i] - 1
                    ack[i] = c.Seq
                    commandPilot(p, c.Want, match.rules)
                }
                const kind = kinds[c.Activate]
                if (kind) {
                    const key = `${kind}Charges` as const
                    const count = p[key]
                    spend(p, kind, frame.time)
                    if (p[key] !== count) used.add(kind)
                }
                fly(province, match.rules, p, frame.carrier === i, frame.time, 1 / FLAG_HZ)
            }
            if (ack[i] !== trace.Ticks[k].Ack[i]) throw Error(`ack at tick ${k + 1} for ${i}`)
            if (actual.spinUntil === source.spinUntil) {
                error = Math.max(error, Math.hypot(p.x - actual.x, p.y - actual.y), Math.abs(wrap(p.heading - actual.heading)), Math.abs(p.side - actual.side))
            } else {
                expect(actual.spinUntil).toBeCloseTo(next.time + match.rules.spin, 9)
            }
            if (Math.abs((p.gustUntil ?? 0) - (actual.gustUntil ?? 0)) > 1e-9 ||
                Math.abs((p.fireUntil ?? 0) - (actual.fireUntil ?? 0)) > 1e-9 ||
                (actual.shieldUntil && Math.abs((p.shieldUntil ?? 0) - actual.shieldUntil) > 1e-9)) {
                throw Error(`bonus at tick ${k + 1} for ${i}`)
            }
            if (actual.side) slides++
            if (actual.boosted) boosts++
            if (actual.gustUntil !== source.gustUntil) gusts++
            const boosted = next.carrier >= 0 && next.carrier !== i && actual.spinUntil <= next.time + 1e-9 && onRibbon(actual, next)
            if (actual.boosted !== boosted) throw Error(`boost at tick ${k + 1} for ${i}`)
        })
        frame = next
    }
    console.log({error, slides, boosts, gusts, doubles, holds, skipped})
    expect(error).toBeLessThan(1e-8)
    expect(used).toEqual(new Set(["gust", "shield", "fire"]))
    expect(Math.min(slides, boosts, gusts, doubles, holds, skipped)).toBeGreaterThan(0)
}

function cause(before: FlagFrame, next: FlagFrame, pilot: number, prior: FlagPilot, predicted: FlagPilot, missed: boolean, lost: boolean, capped: boolean) {
    const p = before.pilots[pilot], q = next.pilots[pilot]
    if (q.spinUntil > p.spinUntil) return "knock"
    if (lost) return "unsent gap"
    if (missed) return "missed step"
    if (capped) return "command cap"
    if (next.carrier !== before.carrier) return "handoff"
    if (p.spinUntil > before.time + 1e-9) return "spin recovery"
    if (p.gustUntil !== q.gustUntil || (p.gustUntil ?? 0) > before.time) return "gust"
    if (p.boosted || q.boosted || crossings.has(prior) || crossings.has(predicted)) return p.side || q.side ? "ribbon at wall" : "ribbon"
    return p.side || q.side ? "wall" : "other"
}

it.skipIf(!tracePath)("replays the Go server's four-pilot chase", () => {
    const trace: Trace = JSON.parse(readFileSync(tracePath!, "utf8"))
    const start = decode(trace.Start)
    if (start?.kind !== "match" || start.match.game !== "flag") throw Error("missing match")
    const match = start.match
    const province = provinceOfGrid(match.grid, () => 0)
    const ticks = trace.Ticks.map(({Wire}) => {
        const event = decode(Wire)
        if (event?.kind !== "tick" || event.tick.game !== "flag") throw Error("missing tick")
        return event.tick
    })
    verifyMovement(province, match, trace, ticks)
    const samples = new Map<string, number[]>()
    const corrected = vi.spyOn(netStats, "corrected")
    const totals = []
    let frozen = 0, worst = 0, jump = 0
    try {
        for (const [pilot, commands] of trace.Commands.entries()) {
            netStats.begin(match.matchId, true)
            const flight = new Flight(province, {...match, pilot}, () => {})
            const sent = commands.map(c => ({seq: c.Seq, want: c.Want, activate: kinds[c.Activate]}))
            let tick = 0, posted = 0, ack = 0, gapUntil = 0
            let previous = flight.current.pilots[pilot]
            for (let frame = 1; tick < ticks.length; frame++) {
                const now = 1000 * frame / (2 * FLAG_HZ)
                const phase = frame % 2 / 2
                const before = flight.current
                const prior = flight.frame(0.5 - phase).pilots[pilot]
                const capped = Math.floor((frame - 1) / 2) - ack >= MAX_PENDING
                let missed = false, lost = ack < gapUntil
                while (tick < ticks.length && trace.Ticks[tick].Arrival[pilot] <= now) {
                    const event = trace.Ticks[tick]
                    missed ||= event.Played[pilot]?.[0]?.Seq === 0
                    lost ||= event.Ack[pilot] > ack + 2
                    ack = event.Ack[pilot]
                    flight.receive({...ticks[tick++], ack}, now / 1000)
                }
                if (!phase && frame / 2 <= sent.length) {
                    const seq = frame / 2
                    const command = sent[seq - 1]
                    const first = trace.Ticks[seq - 1].Sent[pilot]
                    flight.step(command.want, command.activate)
                    if (first) {
                        if (first > posted + 1) gapUntil = first
                        lost ||= ack < gapUntil
                        flight.posted(sent.slice(first - 1, seq))
                        posted = seq
                    }
                }
                const at = corrected.mock.calls.length
                const drawn = flight.draw(phase, 1 / 60, now / 1000).pilots[pilot]
                let distance = corrected.mock.calls[at]?.[0]
                const hit = flight.current.pilots[pilot]
                if (hit.spinUntil > before.pilots[pilot].spinUntil) {
                    distance = Math.hypot(prior.x - hit.x, prior.y - hit.y)
                } else {
                    if (distance) worst = Math.max(worst, distance)
                    if (drawn.spinUntil <= flight.current.time) jump = Math.max(jump, Math.hypot(previous.x - drawn.x, previous.y - drawn.y))
                }
                if (distance !== undefined) {
                    const reason = cause(before, flight.current, pilot, prior, flight.frame(phase).pilots[pilot], missed, lost, capped)
                    const list = samples.get(reason) ?? []
                    list.push(distance)
                    samples.set(reason, list)
                }
                previous = drawn
                if (flight.rivalsAt! - flight.current.time >= RIVAL_LIMIT - 0.001 && !(pilot === 3 && now >= 60000 && now < 61200)) frozen++
            }
            const report = netStats.finish()!
            totals.push({corrections: report.corrections, knocks: report.knocks})
        }
    } finally {
        corrected.mockRestore()
        netStats.finish()
    }
    console.table(Array.from(samples, ([cause, values]) => ({
        cause, count: values.length, p50: percentile(values, 50)?.toFixed(4), p95: percentile(values, 95)?.toFixed(4), max: Math.max(...values).toFixed(4),
    })))
    console.log({totals, frozen, jump})
    expect(totals.reduce((sum, p) => sum + p.knocks, 0)).toBe(samples.get("knock")!.length)
    const baselineErrors = 213
    expect(totals.reduce((sum, p) => sum + p.corrections, 0)).toBeLessThanOrEqual(baselineErrors * 0.2)
    expect(samples.has("other")).toBe(false)
    expect(worst).toBeLessThanOrEqual(0.5)
    expect(frozen).toBe(0)
    expect(jump).toBeLessThan(0.8)
}, 15000)
