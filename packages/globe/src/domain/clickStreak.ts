// Takes in a row, each less than this after the one before. A longer pause breaks the streak.
export const STREAK_BREAK_MS = 1500

// The first take is no streak: the count shows from the second.
export const STREAK_SHOWN_FROM = 2

// The count goes on past this, but the pitch and the size stop growing.
export const STREAK_PEAK = 12

// A semitone a take, as Peggle's pegs.
const SEMITONE = 2 ** (1 / 12)

// How much bigger the count is drawn at each take, from 1 at the first shown.
const GROWTH_STEP = 0.06

export class ClickStreak {
    private count = 0
    private last: number | undefined

    constructor(private readonly now: () => number) {
    }

    // A take the page counted. The streak it makes, 1 after a pause.
    take(): number {
        const at = this.now()
        this.count = this.held(at) ? this.count + 1 : 1
        this.last = at
        return this.count
    }

    // A refused click: the next take starts again from 1.
    break() {
        this.count = 0
        this.last = undefined
    }

    // The streak now, 0 once broken.
    current(): number {
        return this.held(this.now()) ? this.count : 0
    }

    private held(at: number): boolean {
        return this.last !== undefined && at - this.last < STREAK_BREAK_MS
    }
}

export function shownStreak(count: number): boolean {
    return count >= STREAK_SHOWN_FROM
}

// The tile click's pitch, as a multiple of its own: 1 for a first take, a semitone higher each take up to the peak.
export function streakPitch(count: number): number {
    return SEMITONE ** (Math.min(Math.max(count, 1), STREAK_PEAK) - 1)
}

// The count's size, as a multiple of its first: a little bigger each take up to the peak.
export function streakGrowth(count: number): number {
    return 1 + GROWTH_STEP * (Math.min(Math.max(count, STREAK_SHOWN_FROM), STREAK_PEAK) - STREAK_SHOWN_FROM)
}
