const MOVING_RATIO = 1.5
const SETTLE_MS = 200

// A touch drag may have gaps between events. Keep one smaller drawing buffer through the
// gesture and its short tail, then request the resting size even if the camera has stopped.
export class GestureRatio {
    private until = -Infinity
    readonly enabled: boolean
    reduced = false

    constructor(public resting: number, search: string, directed: boolean) {
        this.enabled = !directed && !new URLSearchParams(search).has("gfx")
    }

    drag(at: number) {
        if (this.enabled) this.until = at + SETTLE_MS
    }

    forFrame(at: number, turned: boolean, capturing: boolean): number {
        if (capturing) this.until = -Infinity
        this.reduced = this.resting > MOVING_RATIO && at < this.until && (this.reduced || turned)
        return this.reduced ? MOVING_RATIO : this.resting
    }
}
