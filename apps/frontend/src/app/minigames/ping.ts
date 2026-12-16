export type Quality = "good" | "fair" | "bad"
export type Answer = "heard" | "refused" | "lost"

export const IDLE_MS = 1_000
const WINDOW_MS = 2_000
const STALL_FLOOR_MS = 250
const GOOD_MS = 80
const FAIR_MS = 150
const STEP_MS = 5
const STEP_SHARE = 0.05

export class PingMeter {
    private samples: {at: number, ms: number}[] = []
    private open = new Map<number, number>()
    private next = 0
    private base: number | undefined
    private lostSince: number | undefined

    begin(now = performance.now()): number {
        const id = this.next++
        this.open.set(id, now)
        return id
    }

    end(id: number, answer: Answer, now = performance.now()) {
        const at = this.open.get(id)
        this.open.delete(id)
        if (at === undefined) return
        if (answer === "lost") this.lostSince = Math.min(this.lostSince ?? at, at)
        if (answer !== "heard") return
        this.lostSince = undefined
        this.samples = [...this.samples.filter((s) => now - s.at <= WINDOW_MS), {at: now, ms: now - at}]
    }

    read(now = performance.now()): number | undefined {
        const recent = this.samples.filter((s) => now - s.at <= WINDOW_MS).map((s) => s.ms).sort((a, b) => a - b)
        if (recent.length > 0) this.base = recent[Math.floor((recent.length - 1) / 2)]
        if (this.base === undefined) return undefined
        let oldest = this.lostSince ?? Infinity
        for (const at of this.open.values()) oldest = Math.min(oldest, at)
        const waited = now - oldest
        return waited > Math.max(STALL_FLOOR_MS, 2 * this.base) ? waited : this.base
    }
}

export class PingDisplay {
    shown: number | undefined

    update(ms: number | undefined): number | undefined {
        if (ms === undefined) return this.shown
        if (this.shown === undefined || Math.abs(ms - this.shown) >= Math.max(STEP_MS, this.shown * STEP_SHARE)) this.shown = Math.round(ms)
        return this.shown
    }
}

export function qualityOf(ms: number): Quality {
    if (ms <= GOOD_MS) return "good"
    if (ms <= FAIR_MS) return "fair"
    return "bad"
}

export function barsOf(ms: number): number {
    return {good: 4, fair: 2, bad: 1}[qualityOf(ms)]
}

type Page = Pick<Document, "visibilityState">

export function keepAliveOnScreen(pinger: {keepAlive(): void}, page: Page = document) {
    if (page.visibilityState === "visible") pinger.keepAlive()
}

type Numbers = {number(n: number, options?: Intl.NumberFormatOptions): string}

export function pingText(ms: number, numbers: Numbers): string {
    if (ms < 1_000) return numbers.number(Math.round(ms), {style: "unit", unit: "millisecond", unitDisplay: "short"})
    return numbers.number(ms / 1_000, {style: "unit", unit: "second", unitDisplay: "narrow", minimumFractionDigits: 1, maximumFractionDigits: 1})
        .replace(/(\p{Nd})(\p{L})/u, "$1\u202F$2")
}
