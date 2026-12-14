// The clash ends this device showed, each with when it showed it. The server lists the ends of the last day, so a mark
// older than two days is dropped. Storage as videoStore's: a page without it shows an end once per page.
const KEY = "clickplanet-clashes-seen"
const KEEP_MS = 2 * 24 * 60 * 60 * 1000

let page: Record<string, number> = {}

export function seenEnds(now = Date.now()): Readonly<Record<string, number>> {
    const kept: Record<string, number> = {}
    for (const [id, at] of Object.entries({...readStored(), ...page})) if (now - at < KEEP_MS) kept[id] = at
    return kept
}

export function markSeen(id: string, now = Date.now()) {
    page = {...seenEnds(now), [id]: now}
    try {
        window.localStorage.setItem(KEY, JSON.stringify(page))
    } catch {
        // storage unavailable: the mark lasts as long as the page
    }
}

function readStored(): Record<string, number> {
    try {
        const read: unknown = JSON.parse(window.localStorage.getItem(KEY) ?? "{}")
        if (typeof read !== "object" || read === null) return {}
        return Object.fromEntries(Object.entries(read).filter((entry): entry is [string, number] => typeof entry[1] === "number"))
    } catch {
        return {}
    }
}
