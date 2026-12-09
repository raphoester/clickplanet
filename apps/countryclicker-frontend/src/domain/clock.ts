// Whole seconds left until `endsAt`, rounded down and never below 0: a 45 s match shows 0:45 at its start, not 0:46.
export function secondsLeft(endsAt: Date | undefined, now: number): number {
    if (endsAt === undefined) return 0
    return Math.max(0, Math.floor((endsAt.getTime() - now) / 1000))
}

// "9:05", "0:42".
export function clockOf(seconds: number): string {
    const whole = Math.max(0, Math.floor(seconds))
    return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, "0")}`
}

// The match with its phase's end set from the server's time left, on this device's clock.
export function withTimeLeft<M extends {phase: string, countdownEndsAt?: Date, endsAt?: Date}>(match: M, leftMs: number, now: number): M {
    const end = new Date(now + leftMs)
    if (match.phase === "countdown") return {...match, countdownEndsAt: end}
    if (match.phase === "playing") return {...match, endsAt: end}
    return match
}
