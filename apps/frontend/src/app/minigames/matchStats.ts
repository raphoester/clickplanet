import type {MatchStats} from "../../backends/minigames.ts"

const LINEAR = 512
const BINS_PER_DOUBLING = 64

class Histogram {
    private readonly bins = new Uint32Array(LINEAR + 12 * BINS_PER_DOUBLING + 1)
    count = 0
    max = 0

    add(value: number) {
        const bin = value <= LINEAR ? Math.round(value) : LINEAR + Math.round(Math.log2(value / LINEAR) * BINS_PER_DOUBLING)
        this.bins[Math.min(bin, this.bins.length - 1)]++
        this.count++
        this.max = Math.max(this.max, value)
    }

    percentile(p: number) {
        if (!this.count) return 0
        let rank = Math.ceil(p * this.count / 100)
        for (let i = 0; i < this.bins.length; i++) {
            rank -= this.bins[i]
            if (rank <= 0) {
                const value = i <= LINEAR ? i : LINEAR * 2 ** ((i - LINEAR) / BINS_PER_DOUBLING)
                return Math.round(Math.min(this.max, value))
            }
        }
        return 0
    }
}

export class MatchTotals {
    private readonly rtt = new Histogram()
    private readonly gaps = new Histogram()
    private readonly corrections = new Histogram()
    private readonly fps = new Histogram()
    private lastTick = -1
    private lastFrame = -1
    private over100 = 0
    private over250 = 0
    private knocks = 0
    private slow = 0
    private drawnFrames = 0
    private extrapolated = 0
    private frozen = 0
    private hiddenAt = -1
    private hiddenMs = 0
    private visibleAt: number
    private flying = true

    constructor(readonly matchId: string, private readonly start: number, public touch: boolean) {
        this.visibleAt = start
    }

    private get active() {
        return this.flying && this.hiddenAt < 0
    }

    control(flying: boolean, now: number) {
        if (this.flying === flying) return
        this.flying = flying
        this.lastFrame = this.lastTick = -1
        this.visibleAt = now
    }

    visibility(hidden: boolean, now: number) {
        if (hidden === (this.hiddenAt >= 0)) return
        if (hidden) {
            this.hiddenAt = now
            this.lastFrame = this.lastTick = -1
        } else {
            this.hiddenMs += now - this.hiddenAt
            this.hiddenAt = -1
            this.visibleAt = now
        }
    }

    roundTrip(ms: number, now: number) {
        if (this.active && now - ms >= this.visibleAt) this.rtt.add(ms)
    }

    tick(now: number) {
        if (!this.active) return
        if (this.lastTick >= 0) {
            const gap = now - this.lastTick
            this.gaps.add(gap)
            if (gap > 100) this.over100++
            if (gap > 250) this.over250++
        }
        this.lastTick = now
    }

    knocked() {
        if (this.active) this.knocks++
    }

    corrected(tiles: number) {
        if (this.active) this.corrections.add(tiles * 1000)
    }

    drawn(extrapolated: boolean, frozen: boolean) {
        if (!this.active) return
        this.drawnFrames++
        if (extrapolated) this.extrapolated++
        if (frozen) this.frozen++
    }

    frame(now: number) {
        if (!this.active) return
        if (this.lastFrame >= 0 && now > this.lastFrame) {
            const ms = now - this.lastFrame
            this.fps.add(Math.min(1000, 1000 / ms))
            if (ms > 50) this.slow++
        }
        this.lastFrame = now
    }

    report(now: number): MatchStats | undefined {
        if (!this.flying) return
        const hidden = this.hiddenMs + (this.hiddenAt < 0 ? 0 : now - this.hiddenAt)
        const frames = Math.max(1, this.drawnFrames)
        return {
            matchId: this.matchId, touch: this.touch,
            playedSeconds: Math.round(now - this.start) / 1000, hiddenSeconds: Math.round(hidden) / 1000,
            rttP50Ms: this.rtt.percentile(50), rttP95Ms: this.rtt.percentile(95),
            tickGapP50Ms: this.gaps.percentile(50), tickGapP95Ms: this.gaps.percentile(95), tickGapMaxMs: Math.round(this.gaps.max),
            tickGapsOver100Ms: this.over100, tickGapsOver250Ms: this.over250,
            knocks: this.knocks, corrections: this.corrections.count,
            correctionP50Tiles: this.corrections.percentile(50) / 1000,
            correctionP95Tiles: this.corrections.percentile(95) / 1000,
            correctionMaxTiles: Math.round(this.corrections.max) / 1000,
            extrapolatedShare: Math.round(10000 * this.extrapolated / frames) / 10000,
            frozenShare: Math.round(10000 * this.frozen / frames) / 10000,
            fpsP50: this.fps.percentile(50), fpsP5: this.fps.percentile(5), framesOver50Ms: this.slow,
        }
    }
}
