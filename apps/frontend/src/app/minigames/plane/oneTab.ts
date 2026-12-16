export const PLANE_CHANNEL = "clickplanet:plane"
// Above every command another tab may still have in flight: the server drops a number at or below the last it took.
export const TAKEOVER_SEQ = 300

export type Claim = {matchId: string, at: number, tab: string}

function isClaim(data: unknown): data is Claim {
    if (typeof data !== "object" || data === null) return false
    const claim = data as Claim
    return typeof claim.matchId === "string" && typeof claim.at === "number" && typeof claim.tab === "string"
}

export function supersedes(theirs: Claim, mine: Claim): boolean {
    return theirs.matchId === mine.matchId && (theirs.at > mine.at || (theirs.at === mine.at && theirs.tab > mine.tab))
}

export type MatchClaim = {claim: () => void, close: () => void}

type Page = Pick<Document, "visibilityState" | "addEventListener" | "removeEventListener">

export function claimMatch(matchId: string, onLost: () => void, onShown: () => void = () => undefined, page: Page = document): MatchClaim {
    if (typeof BroadcastChannel === "undefined") return {claim: () => undefined, close: () => undefined}
    const tab = Math.random().toString(36).slice(2)
    let mine: Claim = {matchId, at: Date.now(), tab}
    const channel = new BroadcastChannel(PLANE_CHANNEL)
    channel.onmessage = (event: MessageEvent) => {
        if (isClaim(event.data) && supersedes(event.data, mine)) onLost()
    }
    const claim = () => {
        mine = {matchId, at: Date.now(), tab}
        channel.postMessage(mine)
    }
    const shown = () => {
        if (page.visibilityState !== "visible") return
        claim()
        onShown()
    }
    if (page.visibilityState === "visible") claim()
    else onLost()
    page.addEventListener("visibilitychange", shown)
    return {
        claim,
        close: () => {
            page.removeEventListener("visibilitychange", shown)
            channel.close()
        },
    }
}
