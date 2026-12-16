export type MatchClock = {duration: number, elapsed: number}

export const FINAL_SECONDS = 10
export const CRITICAL_SECONDS = 3

// Negative elapsed time is the lead-in. Keep the whole round on the
// clock until play starts, and the last second visible until time is up.
export function secondsLeft({duration, elapsed}: MatchClock) {
    return Math.max(0, Math.ceil(duration - Math.max(0, elapsed)))
}
