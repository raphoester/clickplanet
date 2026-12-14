export type ClashPhase =
    | "open"
    | "locking"
    | "reopening"
    | "locked"
    | "playing"
    | "settling"
    | "finished"
    | "cancelling"
    | "cancelled"
    // A phase this build does not know: shown as not open, never acted on.
    | "unknown"

// A bet of 0 names no epicentre: epicentre 0.
export type Bet = {epicentre: number, count: number}

export type ClashPlayer = {
    accountId: string
    country: string
    bet: Bet
    ready: boolean
    // It held fewer tiles than its bet, when the bet was set or at the last lock.
    short: boolean
    // The tiles its bet puts at stake, for the globe: the locked ones once locked; fewer than the count when short.
    stake: number[]
    // The player's level when it sat, as the server tells it; none from a server that does not.
    level?: number
}

export type Clash = {
    id: string
    version: number
    organiser: string
    board: string
    province: number
    centre: number
    teamSize: number
    phase: ClashPhase
    players: ClashPlayer[]
    openedAt: number
    startsAt?: number
}

export type ClashRules = {
    organiserLevel: number
    regionSharePercent: number
    leastRegionTiles: number
    mostBet: number
    mostTeamSize: number
    mostCountries: number
    freeOrganised: number
    freeJoined: number
    startDelayMs: number
}

export type Outcome = {accountId: string, won: number, lost: number}

export type Gift = {from: string, to: string, tiles: number}

// A player's locked tiles.
export type Stake = {accountId: string, tiles: number[]}

export type CancelReason = "organiserLeft" | "matchLost" | "planetRefused" | "operator" | "switchedOff" | "unknown"

// A player left by choice, or it pledged another flag before the bets were locked.
export type LeaveReason = "chose" | "flagChanged" | "unknown"

// Why a locking stopped: a player's flag changed, or the map takes no lock for now (no bet is short).
export type StopReason = "flagChanged" | "mapBusy" | "unknown"

export type ClashFact =
    // The stream (re)opened: what it told before is not known to be whole.
    | {kind: "live"}
    | {kind: "opened", clash: Clash}
    | {kind: "joined", clashId: string, version: number, accountId: string, country: string, level?: number}
    | {kind: "left", clashId: string, version: number, accountId: string, reason: LeaveReason}
    | {kind: "kicked", clashId: string, version: number, accountId: string}
    | {kind: "betChanged", clashId: string, version: number, accountId: string, bet: Bet, stake: number[], short: boolean}
    | {kind: "readyMarked", clashId: string, version: number, accountId: string}
    | {kind: "readyCleared", clashId: string, version: number}
    | {kind: "locking", clashId: string, version: number}
    | {kind: "locked", clashId: string, version: number, startsAt: number, stakes: Stake[]}
    | {kind: "short", clashId: string, version: number, accountId: string, count: number, held: number, stake: number[]}
    | {kind: "stopped", clashId: string, version: number, reason: StopReason}
    | {kind: "reopened", clashId: string, version: number}
    | {kind: "started", clashId: string, version: number, matchId: string}
    | {kind: "settling", clashId: string, version: number, ranking: string[]}
    | {kind: "finished", clashId: string, version: number, ranking: string[], outcomes: Outcome[], gifts: Gift[]}
    | {kind: "cancelling", clashId: string, version: number, reason: CancelReason}
    | {kind: "cancelled", clashId: string, version: number, reason: CancelReason}

// The caller's free tiles nearest a tile, nearest first, on the board the world plays.
export type HeldTiles = {board: string, tiles: number[]}

export interface ClashesBackend {
    follow(onFact: (fact: ClashFact) => void): () => void

    rules(): Promise<ClashRules>

    list(): Promise<Clash[]>

    mine(): Promise<Clash | undefined>

    create(province: number, teamSize: number, count: number): Promise<string>

    join(clashId: string): Promise<void>

    leave(clashId: string): Promise<void>

    setBet(clashId: string, bet: Bet): Promise<void>

    markReady(clashId: string): Promise<void>

    kick(clashId: string, accountId: string): Promise<void>

    lock(clashId: string): Promise<void>

    // A read the server refuses for its pace waits and asks again: it never answers a refusal.
    heldTiles(near: number, signal?: AbortSignal): Promise<HeldTiles>
}

export type ClashRefusal =
    | "dailyLimit"
    | "mayNotOrganise"
    | "full"
    | "kicked"
    | "notOpen"
    | "busy"
    | "noFlag"
    | "signedOut"
    | "tooFast"
    // The server does not know the bet's tile: the map changed under the page.
    | "mapChanged"

export class ClashRefused extends Error {
    constructor(readonly reason: ClashRefusal) {
        super(`the clashes refused: ${reason}`)
        this.name = "ClashRefused"
    }
}

// A clash still waiting for players: one can join, leave, bet and ready it.
export function isOpen(clash: Clash): boolean {
    return clash.phase === "open"
}

// A clash that is over, for good or cancelled: the page lets it go.
export function isOver(clash: Clash): boolean {
    return clash.phase === "finished" || clash.phase === "cancelled"
}
