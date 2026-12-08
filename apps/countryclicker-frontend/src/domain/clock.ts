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
