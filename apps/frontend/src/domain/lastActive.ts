const MINUTE_MS = 60_000
const HOUR_MS = 3_600_000
const DAY_MS = 86_400_000

// The whole UTC days from day (YYYY-MM-DD) to now's UTC day, never below 0.
export function daysSince(day: string, now: number): number {
    return Math.max(0, Math.floor(now / DAY_MS) - Math.floor(Date.parse(day) / DAY_MS))
}

export type SinceSeen = {unit: "now"} | {unit: "minute" | "hour" | "day", count: number}

// The whole units from at to now: minutes under an hour, hours under a day, then days; under a minute is now.
export function sinceSeen(at: number, now: number): SinceSeen {
    const elapsed = Math.max(0, now - at)
    if (elapsed < MINUTE_MS) return {unit: "now"}
    if (elapsed < HOUR_MS) return {unit: "minute", count: Math.floor(elapsed / MINUTE_MS)}
    if (elapsed < DAY_MS) return {unit: "hour", count: Math.floor(elapsed / HOUR_MS)}
    return {unit: "day", count: Math.floor(elapsed / DAY_MS)}
}
