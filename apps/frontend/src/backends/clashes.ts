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
    // The players the organiser sent out: the server refuses them a seat again.
    kicked: string[]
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

// The tiles a winner took.
export type Award = {accountId: string, tiles: number[]}

// A clash of the caller's that ended: its result, or why it was called off.
export type EndedClash =
    | {kind: "finished", clash: Clash, ranking: string[], outcomes: Outcome[], gifts: Gift[], awards: Award[]}
    | {kind: "cancelled", clash: Clash, reason: CancelReason}

// The clashes the caller organised and joined in this game day, as the daily limits count them.
export type Allowance = {organised: number, joined: number, dayEndsAt: number}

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

    // The caller's ended clashes whose result it has not seen, on any device, the newest first: ten at most.
    ended(): Promise<EndedClash[]>

    // The caller saw the clash's result: the server keeps it, and ended() no longer answers the clash. A mark refused for
    // the pace waits and asks again, as heldTiles.
    markSeen(clashId: string): Promise<void>

    // A read the server refuses for its pace waits and asks again, as heldTiles.
    allowance(signal?: AbortSignal): Promise<Allowance>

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
    // The player holds fewer tiles than its bet now.
    | "shortBet"
    // A start before every player was ready, or before every country's seats were taken.
    | "notReady"
    | "teamsNotFull"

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

// The tiles a clash puts at stake: each player's stake as it is now, short of its bet when the player holds fewer.
export function potOf(clash: Clash): number {
    return clash.players.reduce((sum, player) => sum + player.stake.length, 0)
}

// A clash that is over, for good or cancelled: the page lets it go.
export function isOver(clash: Clash): boolean {
    return clash.phase === "finished" || clash.phase === "cancelled"
}
