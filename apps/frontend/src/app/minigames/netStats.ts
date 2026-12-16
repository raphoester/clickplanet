import {MatchTotals} from "./matchStats.ts"

export const WINDOW_MS = 10_000

export type Drawn = "interpolated" | "extrapolated" | "frozen"

type Sample = {at: number, v: number}

class Series {
    private items: Sample[] = []

    push(at: number, v: number) {
        this.items.push({at, v})
        this.prune(at)
    }

    prune(now: number) {
        let k = 0
        while (k < this.items.length && now - this.items[k].at > WINDOW_MS) k++
        if (k > 0) this.items.splice(0, k)
    }

    values(now: number): number[] {
        this.prune(now)
        return this.items.map((s) => s.v)
    }

    times(now: number): number[] {
        this.prune(now)
        return this.items.map((s) => s.at)
    }

    clear() {
        this.items = []
    }
}

export function percentile(values: number[], p: number): number | undefined {
    if (values.length === 0) return undefined
    const sorted = values.slice().sort((a, b) => a - b)
    const rank = Math.ceil((p / 100) * sorted.length)
    return sorted[Math.min(sorted.length - 1, Math.max(0, rank - 1))]
}

export function gapsOf(times: number[]): number[] {
    const gaps: number[] = []
    for (let k = 1; k < times.length; k++) gaps.push(times[k] - times[k - 1])
    return gaps
}

export function countOver(values: number[], limit: number): number {
    return values.filter((v) => v > limit).length
}

export type Spread = {p50?: number, p90?: number, p95?: number, max?: number, n: number}

function spread(values: number[]): Spread {
    return {
        p50: percentile(values, 50), p90: percentile(values, 90), p95: percentile(values, 95),
        max: values.length ? Math.max(...values) : undefined, n: values.length,
    }
}

export type NetReport = {
    seconds: number
    rtt: Spread
    sendGaps: Spread
    tickGaps: Spread & {over100: number, over250: number}
    knocks: number
    corrections: {perSecond: number, p50?: number, p95?: number, max?: number, n: number}
    behind: Spread & {frames: number, extrapolated: number, frozen: number}
    fps: {p50?: number, p5?: number, slow: number, frames: number}
}

export class NetStats {
    private match?: MatchTotals
    private readonly rtts = new Series()
    private readonly sends = new Series()
    private readonly ticks = new Series()
    private readonly corrections = new Series()
    private readonly knocks = new Series()
    private readonly behind = new Series()
    private readonly drawnHow = new Series()
    private readonly frameTimes = new Series()
    private since: number

    constructor(readonly on: boolean, now = nowMs()) {
        this.since = now
    }

    get measuring() {
        return this.on || this.match !== undefined
    }

    begin(matchId: string, touch: boolean, now = nowMs()) {
        this.match = new MatchTotals(matchId, now, touch)
        return this.match
    }

    control(matchId: string, flying: boolean, now = nowMs()) {
        if (this.match?.matchId === matchId) this.match.control(flying, now)
    }

    finish(now = nowMs()) {
        const totals = this.match
        this.match = undefined
        return totals?.report(now)
    }

    reset(now = nowMs()) {
        for (const s of [this.rtts, this.sends, this.ticks, this.knocks, this.corrections, this.behind, this.drawnHow, this.frameTimes]) s.clear()
        this.since = now
    }

    roundTrip(ms: number, now = nowMs()) {
        this.match?.roundTrip(ms, now)
        if (this.on) this.rtts.push(now, ms)
    }

    sent(now = nowMs()) {
        if (this.on) this.sends.push(now, 0)
    }

    tick(now = nowMs()) {
        this.match?.tick(now)
        if (this.on) this.ticks.push(now, 0)
    }

    knocked(now?: number) {
        this.match?.knocked()
        if (this.on) this.knocks.push(now ?? nowMs(), 1)
    }

    corrected(tiles: number, now?: number) {
        this.match?.corrected(tiles)
        if (this.on) this.corrections.push(now ?? nowMs(), tiles)
    }

    drawn(behindMs: number, how: Drawn, now?: number) {
        this.rivals(behindMs, how === "extrapolated", how === "frozen", now)
    }

    rivals(behindMs: number, extrapolated: boolean, frozen: boolean, now?: number) {
        this.match?.drawn(extrapolated, frozen)
        if (!this.on) return
        const at = now ?? nowMs()
        this.behind.push(at, behindMs)
        this.drawnHow.push(at, frozen ? 2 : extrapolated ? 1 : 0)
    }

    frame(now = nowMs()) {
        this.match?.frame(now)
        if (this.on) this.frameTimes.push(now, 0)
    }

    report(now = nowMs()): NetReport {
        const seconds = Math.max(1e-3, Math.min(WINDOW_MS, now - this.since) / 1000)
        const tickGaps = gapsOf(this.ticks.times(now))
        const sizes = this.corrections.values(now)
        const how = this.drawnHow.values(now)
        const frameGaps = gapsOf(this.frameTimes.times(now))
        const fps = frameGaps.filter((ms) => ms > 0).map((ms) => 1000 / ms)
        return {
            seconds,
            rtt: spread(this.rtts.values(now)),
            sendGaps: spread(gapsOf(this.sends.times(now))),
            tickGaps: {...spread(tickGaps), over100: countOver(tickGaps, 100), over250: countOver(tickGaps, 250)},
            knocks: this.knocks.values(now).length,
            corrections: {perSecond: sizes.length / seconds, ...spread(sizes)},
            behind: {...spread(this.behind.values(now)), frames: how.length, extrapolated: how.filter((v) => v === 1).length, frozen: how.filter((v) => v === 2).length},
            fps: {p50: percentile(fps, 50), p5: percentile(fps, 5), slow: countOver(frameGaps, 50), frames: frameGaps.length},
        }
    }
}

function ms(v: number | undefined): string {
    return v === undefined ? "-" : String(Math.round(v))
}

function tiles(v: number | undefined): string {
    return v === undefined ? "-" : v.toFixed(2)
}

function share(part: number, whole: number): string {
    return whole === 0 ? "-" : `${Math.round((part / whole) * 100)}%`
}

export function reportLines(r: NetReport): string[] {
    return [
        `input rtt ms: p50 ${ms(r.rtt.p50)} p90 ${ms(r.rtt.p90)} max ${ms(r.rtt.max)} (n ${r.rtt.n})`,
        `input gap ms: p50 ${ms(r.sendGaps.p50)} p95 ${ms(r.sendGaps.p95)} max ${ms(r.sendGaps.max)} (n ${r.sendGaps.n})`,
        `tick gap ms: p50 ${ms(r.tickGaps.p50)} p95 ${ms(r.tickGaps.p95)} max ${ms(r.tickGaps.max)} >100 ${r.tickGaps.over100} >250 ${r.tickGaps.over250} (n ${r.tickGaps.n})`,
        `corrections: ${r.corrections.perSecond.toFixed(1)}/s size p50 ${tiles(r.corrections.p50)} p95 ${tiles(r.corrections.p95)} max ${tiles(r.corrections.max)} tiles (n ${r.corrections.n}) knocks ${r.knocks}`,
        `others behind ms: p50 ${ms(r.behind.p50)} p95 ${ms(r.behind.p95)} max ${ms(r.behind.max)} extrapolated ${share(r.behind.extrapolated, r.behind.frames)} frozen ${share(r.behind.frozen, r.behind.frames)}`,
        `fps: p50 ${ms(r.fps.p50)} p5 ${ms(r.fps.p5)} frames >50ms ${r.fps.slow} (n ${r.fps.frames})`,
    ]
}

export function reportText(r: NetReport, game: string, at: Date): string {
    return [`net stats ${game}, last ${Math.round(r.seconds)} s, ${at.toISOString()}`, ...reportLines(r)].join("\n")
}

function nowMs(): number {
    return performance.now()
}

function enabled(): boolean {
    try {
        return new URLSearchParams(window.location.search).get("net") === "1"
    } catch {
        return false
    }
}

export const netStats = new NetStats(enabled())
