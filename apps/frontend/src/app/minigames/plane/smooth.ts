export type Offset = {x: number, y: number}

export function settle(err: Offset, dt: number, tau: number, maxSpeed: number, grow = 0): Offset {
    const size = Math.hypot(err.x, err.y)
    if (size < 1e-6) return {x: 0, y: 0}
    const shrink = Math.min(size * (1 - Math.exp(-dt / tau)), (maxSpeed + size * grow) * dt)
    const k = (size - shrink) / size
    return {x: err.x * k, y: err.y * k}
}

export function settleAngle(err: number, dt: number, tau: number, maxRate: number): number {
    const size = Math.abs(err)
    if (size < 1e-6) return 0
    const shrink = Math.min(size * (1 - Math.exp(-dt / tau)), maxRate * dt)
    return Math.sign(err) * (size - shrink)
}

export function softAhead(seconds: number, free: number, cap: number): number {
    if (seconds <= free) return Math.max(0, seconds)
    const room = cap - free
    return free + room * (1 - Math.exp(-(seconds - free) / room))
}

export class PeakHold {
    private readonly peaks: {at: number, value: number}[] = []

    constructor(private readonly hold: number) {}

    push(at: number, value: number): number {
        while (this.peaks.length > 0 && this.peaks[this.peaks.length - 1].value <= value) this.peaks.pop()
        this.peaks.push({at, value})
        while (this.peaks[0].at < at - this.hold) this.peaks.shift()
        return this.peaks[0].value
    }
}
