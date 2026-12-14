// One tab of a browser flies a match: the last to claim it. The others stand down and may claim it back. The tabs talk
// as the moments close in every tab (announcements/useMomentsAcrossTabs.ts).
export const PLANE_CHANNEL = "clickplanet:plane"

export type Claim = {matchId: string, at: number, tab: string}

function isClaim(data: unknown): data is Claim {
    if (typeof data !== "object" || data === null) return false
    const claim = data as Claim
    return typeof claim.matchId === "string" && typeof claim.at === "number" && typeof claim.tab === "string"
}

// Two tabs that claim in the same millisecond: the tab ids decide.
export function supersedes(theirs: Claim, mine: Claim): boolean {
    return theirs.matchId === mine.matchId && (theirs.at > mine.at || (theirs.at === mine.at && theirs.tab > mine.tab))
}

export type MatchClaim = {claim: () => void, close: () => void}

export function claimMatch(matchId: string, onLost: () => void): MatchClaim {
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
    claim()
    return {claim, close: () => channel.close()}
}
