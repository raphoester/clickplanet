const DAY_MS = 86_400_000

// The whole UTC days from day (YYYY-MM-DD) to now's UTC day, never below 0.
export function daysSince(day: string, now: number): number {
    return Math.max(0, Math.floor(now / DAY_MS) - Math.floor(Date.parse(day) / DAY_MS))
}
