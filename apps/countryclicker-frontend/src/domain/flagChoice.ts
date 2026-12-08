import timezonesData from "moment-timezone/data/meta/latest.json"

// ClickPlanet's countryPreference and visitorCountry, for a game with no stored choice: the flag of the link, else of the
// browser's time zone, else France; each only when it can play on the board, that is when it has a capital there.

export const FLAG_PARAM = "f"

export const FALLBACK_FLAG = "fr"

const timezones = timezonesData as {
    zones: {
        [key: string]: {
            countries: string[]
        }
    }
}

export function countryFromTimeZone(timeZone: string | undefined): string | undefined {
    if (!timeZone) return undefined
    return timezones.zones[timeZone]?.countries?.[0]?.toLowerCase()
}

export function currentTimeZone(): string | undefined {
    try {
        return Intl.DateTimeFormat().resolvedOptions().timeZone
    } catch {
        return undefined
    }
}

export function chooseFlag(url: URL, timeZone: string | undefined, playable: ReadonlySet<string>): string {
    const linked = url.searchParams.get(FLAG_PARAM)?.trim().toLowerCase()
    for (const flag of [linked, countryFromTimeZone(timeZone), FALLBACK_FLAG]) {
        if (flag && playable.has(flag)) return flag
    }
    return [...playable][0] ?? FALLBACK_FLAG
}
