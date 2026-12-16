import {describe, expect, it} from "vitest"
import {countOver, gapsOf, NetStats, percentile, reportText} from "./netStats.ts"

describe("percentile", () => {
    it("takes the nearest rank of the sorted values", () => {
        const values = [50, 10, 40, 20, 30, 60, 70, 80, 90, 100]
        expect(percentile(values, 50)).toBe(50)
        expect(percentile(values, 90)).toBe(90)
        expect(percentile(values, 95)).toBe(100)
        expect(percentile(values, 5)).toBe(10)
        expect(percentile(values, 100)).toBe(100)
    })

    it("has nothing to say about no values", () => {
        expect(percentile([], 50)).toBeUndefined()
    })

    it("gives the one value for any rank", () => {
        expect(percentile([7], 0)).toBe(7)
        expect(percentile([7], 99)).toBe(7)
    })
})

describe("gaps", () => {
    it("are the times between neighbours", () => {
        expect(gapsOf([0, 50, 100, 400, 410])).toEqual([50, 50, 300, 10])
        expect(gapsOf([5])).toEqual([])
    })

    it("count only those strictly over a limit", () => {
        expect(countOver([50, 100, 101, 300], 100)).toBe(2)
        expect(countOver([50, 100, 101, 300], 250)).toBe(1)
    })
})

describe("NetStats", () => {
    it("records nothing when off", () => {
        const stats = new NetStats(false, 0)
        stats.roundTrip(40, 10)
        stats.tick(10)
        stats.corrected(1, 10)
        expect(stats.report(20).rtt.n).toBe(0)
        expect(stats.report(20).tickGaps.n).toBe(0)
        expect(stats.report(20).corrections.n).toBe(0)
    })

    it("shows a stall and its burst in the tick gaps", () => {
        const stats = new NetStats(true, 0)
        const arrivals = [0, 50, 100, 150, 500, 501, 502, 503, 550, 600]
        for (const at of arrivals) stats.tick(at)
        const r = stats.report(600)
        expect(r.tickGaps.n).toBe(9)
        expect(r.tickGaps.max).toBe(350)
        expect(r.tickGaps.over100).toBe(1)
        expect(r.tickGaps.over250).toBe(1)
        expect(r.tickGaps.p50).toBe(50)
    })

    it("forgets what is older than ten seconds", () => {
        const stats = new NetStats(true, 0)
        stats.roundTrip(900, 1_000)
        stats.roundTrip(40, 11_500)
        stats.roundTrip(60, 12_000)
        const r = stats.report(12_000)
        expect(r.rtt.n).toBe(2)
        expect(r.rtt.max).toBe(60)
        expect(r.seconds).toBe(10)
    })

    it("counts corrections per second over the time measured", () => {
        const stats = new NetStats(true, 0)
        for (let k = 0; k < 8; k++) stats.corrected(k === 7 ? 2 : 0.1, 100 + k * 100)
        stats.knocked(102)
        expect(stats.report(4000).knocks).toBe(1)
        expect(stats.report(4000).corrections.p50).toBe(0.1)
        const r = stats.report(4_000)
        expect(r.corrections.perSecond).toBe(2)
        expect(r.corrections.max).toBe(2)
        expect(r.corrections.p95).toBe(2)
    })

    it("counts how the other pilots were drawn", () => {
        const stats = new NetStats(true, 0)
        stats.drawn(100, "interpolated", 10)
        stats.drawn(110, "extrapolated", 20)
        stats.drawn(300, "frozen", 30)
        stats.drawn(120, "interpolated", 40)
        const r = stats.report(50)
        expect(r.behind.frames).toBe(4)
        expect(r.behind.extrapolated).toBe(1)
        expect(r.behind.frozen).toBe(1)
        expect(r.behind.max).toBe(300)
    })

    it("reads frames as rates and counts the slow ones", () => {
        const stats = new NetStats(true, 0)
        const times = [0, 16, 32, 48, 64, 144, 160]
        for (const at of times) stats.frame(at)
        const r = stats.report(160)
        expect(r.fps.frames).toBe(6)
        expect(r.fps.slow).toBe(1)
        expect(r.fps.p50).toBeCloseTo(62.5)
        expect(r.fps.p5).toBeCloseTo(12.5)
    })

    it("copies as plain lines", () => {
        const stats = new NetStats(true, 0)
        stats.roundTrip(42, 100)
        stats.sent(100)
        stats.sent(166)
        const text = reportText(stats.report(1_000), "plane", new Date(Date.UTC(2026, 11, 16, 19, 0, 0)))
        expect(text.split("\n")).toEqual([
            "net stats plane, last 1 s, 2026-12-16T19:00:00.000Z",
            "input rtt ms: p50 42 p90 42 max 42 (n 1)",
            "input gap ms: p50 66 p95 66 max 66 (n 1)",
            "tick gap ms: p50 - p95 - max - >100 0 >250 0 (n 0)",
            "corrections: 0.0/s size p50 - p95 - max - tiles (n 0) knocks 0",
            "others behind ms: p50 - p95 - max - extrapolated - frozen -",
            "fps: p50 - p5 - frames >50ms 0 (n 0)",
        ])
    })
})

describe("whole match totals", () => {
    it("keeps the first ten seconds when the panel rolls over or resets", () => {
        const stats = new NetStats(true, 0)
        stats.begin("m", true, 0)
        for (let i = 1; i <= 20; i++) {
            stats.roundTrip(i * 5, i * 100)
            stats.corrected(i / 100, i * 100)
        }
        stats.knocked(2000)
        stats.reset(12_000)
        for (const at of [12000, 12100, 12201, 12451, 12702]) stats.tick(at)
        for (const at of [12000, 12016, 12032, 12082, 12162]) stats.frame(at)
        stats.rivals(80, true, true, 12000)
        stats.drawn(75, "extrapolated", 12016)
        stats.drawn(72, "interpolated", 12032)
        stats.drawn(72, "interpolated", 12082)
        expect(stats.report(13_000).rtt.n).toBe(0)
        expect(stats.finish(13_000)).toEqual({
            matchId: "m", touch: true, playedSeconds: 13, hiddenSeconds: 0,
            rttP50Ms: 50, rttP95Ms: 95,
            tickGapP50Ms: 101, tickGapP95Ms: 251, tickGapMaxMs: 251,
            tickGapsOver100Ms: 3, tickGapsOver250Ms: 1,
            knocks: 1, corrections: 20, correctionP50Tiles: 0.1, correctionP95Tiles: 0.19, correctionMaxTiles: 0.2,
            extrapolatedShare: 0.5, frozenShare: 0.25,
            fpsP50: 20, fpsP5: 13, framesOver50Ms: 1,
        })
        expect(stats.finish(14_000)).toBeUndefined()
    })

    it("ignores hidden samples, bridging gaps and in-flight inputs with the panel off", () => {
        const stats = new NetStats(false, 0)
        const match = stats.begin("first", false, 0)
        expect(stats.measuring).toBe(true)
        stats.tick(1)
        stats.frame(1)
        stats.roundTrip(30, 50)
        match.visibility(true, 100)
        match.visibility(true, 200)
        stats.tick(2000)
        stats.frame(2000)
        stats.corrected(1.5)
        stats.knocked(2000)
        stats.drawn(300, "frozen")
        stats.roundTrip(800, 2000)
        match.visibility(false, 5100)
        stats.roundTrip(5100, 5110)
        stats.tick(5120)
        stats.tick(5153)
        stats.frame(5120)
        stats.frame(5140)
        stats.drawn(40, "extrapolated")
        match.visibility(true, 6100)
        expect(stats.report(8100).tickGaps.n).toBe(0)
        expect(stats.finish(8100)).toMatchObject({
            playedSeconds: 8.1, hiddenSeconds: 7, touch: false,
            rttP95Ms: 30, tickGapMaxMs: 33, tickGapsOver100Ms: 0,
            fpsP5: 50, framesOver50Ms: 0, knocks: 0, corrections: 0,
            extrapolatedShare: 1, frozenShare: 0,
        })
        expect(stats.measuring).toBe(false)
        stats.begin("next", false, 8200)
        stats.roundTrip(1000, 8300)
        expect(stats.finish(8400)).toMatchObject({matchId: "next", rttP95Ms: 0, tickGapMaxMs: 0, fpsP50: 0, hiddenSeconds: 0})
    })

    it("keeps large stalls and corrections in the tail without capping their maxima", () => {
        const stats = new NetStats(false)
        stats.begin("m", false, 0)
        stats.tick(10)
        stats.tick(5500)
        stats.corrected(23.456)
        const report = stats.finish(6000)!
        expect(report.tickGapMaxMs).toBe(5490)
        expect(report.tickGapP95Ms).toBeGreaterThan(5400)
        expect(report.correctionMaxTiles).toBe(23.456)
        expect(report.correctionP95Tiles).toBeGreaterThan(23)
    })

    it("leaves the report to the tab that has control at the finish", () => {
        const stats = new NetStats(false)
        stats.begin("m", false, 0)
        stats.tick(50)
        stats.control("m", false, 100)
        stats.tick(3000)
        stats.corrected(3)
        stats.control("m", true, 4000)
        stats.tick(4100)
        stats.control("other", false, 4200)
        expect(stats.finish(4500)).toMatchObject({corrections: 0, tickGapMaxMs: 0})
        stats.begin("new", false, 5000)
        stats.control("new", false, 5100)
        expect(stats.finish(5200)).toBeUndefined()
    })
})
