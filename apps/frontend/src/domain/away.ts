// A tab hidden for less is a glance at another app, not a return.
export const AWAY_MS = 10 * 60_000

export type LastSeen = {at: number, flag: string}

export function lastSeenOf(stored: string | null): LastSeen | undefined {
    if (stored === null) return undefined
    try {
        const {at, flag} = JSON.parse(stored) as Partial<LastSeen>
        return typeof at === "number" && typeof flag === "string" && flag !== "" ? {at, flag} : undefined
    } catch {
        return undefined
    }
}

export function awayFrom(seen: LastSeen | undefined, now: number): LastSeen | undefined {
    return seen && now - seen.at >= AWAY_MS ? seen : undefined
}
