// ClickPlanet's landing (apps/frontend/src/domain/landing.ts), for the arrival the page sends at each load.
export const SOURCE_TAG_PARAM = "s"

export type Arrival = {
    host: string
    source: string
    referrer: string
}

export function arrivalOf(url: URL, referrer: string): Arrival {
    return {
        host: url.hostname.toLowerCase(),
        source: url.searchParams.get(SOURCE_TAG_PARAM)?.trim().toLowerCase() ?? "",
        referrer: hostOf(referrer, url.hostname),
    }
}

// The host alone: the path and the query of the page before may say who the player is.
function hostOf(referrer: string, own: string): string {
    try {
        const host = new URL(referrer).hostname.toLowerCase()
        return host === own.toLowerCase() ? "" : host
    } catch {
        return ""
    }
}
