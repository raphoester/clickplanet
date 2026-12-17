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
    | "unknown"

export const CLASH_GAMES = ["plane", "loop", "flag"] as const

export type ClashGame = typeof CLASH_GAMES[number]

export type ClashBetMode = "simple" | "custom"

export type Bet = {epicentre: number, count: number}

export type ClashPlayer = {
    accountId: string
    country: string
    bet: Bet
    ready: boolean
    short: boolean
    stake: number[]
    level?: number
}

export type Clash = {
    id: string
    version: number
    organiser: string
    board: string
    province: number
    centre: number
    buyIn?: number
    teamSize: number
    game: ClashGame
    phase: ClashPhase
    players: ClashPlayer[]
    openedAt: number
    startsAt?: number
    kicked: string[]
    test?: true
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
    games: ClashGame[]
}

export type Outcome = {accountId: string, won: number, lost: number}

export type Gift = {from: string, to: string, tiles: number}

export type Stake = {accountId: string, tiles: number[]}

export type Award = {accountId: string, tiles: number[]}

export type EndedClash =
    | {kind: "finished", clash: Clash, ranking: string[], outcomes: Outcome[], gifts: Gift[], awards: Award[]}
    | {kind: "cancelled", clash: Clash, reason: CancelReason}

export type Allowance = {organised: number, joined: number, dayEndsAt: number}

export type CancelReason = "organiserLeft" | "matchLost" | "planetRefused" | "operator" | "switchedOff" | "unknown"

export type LeaveReason = "chose" | "flagChanged" | "unknown"

export type StopReason = "flagChanged" | "mapBusy" | "unknown"

export type ClashFact =
    | {kind: "live"}
    | {kind: "opened", clash: Clash}
    | {kind: "joined", clashId: string, version: number, accountId: string, country: string, level?: number}
    | {kind: "left", clashId: string, version: number, accountId: string, reason: LeaveReason}
    | {kind: "kicked", clashId: string, version: number, accountId: string}
    | {kind: "betChanged", clashId: string, version: number, accountId: string, bet: Bet, stake: number[], short: boolean}
    | {kind: "changed", clashId: string, version: number, game: ClashGame, teamSize: number, wasGame: ClashGame, wasTeamSize: number}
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

export type HeldTiles = {board: string, tiles: number[]}

export interface ClashesBackend {
    follow(onFact: (fact: ClashFact) => void): () => void

    rules(): Promise<ClashRules>

    list(): Promise<Clash[]>

    mine(): Promise<Clash | undefined>

    ended(): Promise<EndedClash[]>

    markSeen(clashId: string): Promise<void>

    allowance(signal?: AbortSignal): Promise<Allowance>

    create(province: number, game: ClashGame, teamSize: number, count: number, mode: ClashBetMode): Promise<string>

    join(clashId: string, buyIn: number | undefined): Promise<void>

    leave(clashId: string): Promise<void>

    setBet(clashId: string, bet: Bet): Promise<void>

    markReady(clashId: string): Promise<void>

    kick(clashId: string, accountId: string): Promise<void>

    lock(clashId: string): Promise<void>

    change(clashId: string, game: ClashGame, teamSize: number): Promise<void>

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
    | "mapChanged"
    | "shortBet"
    | "notReady"
    | "teamsNotFull"
    | "gameNotOffered"
    | "seatsTaken"
    | "sameNetwork"

export class ClashRefused extends Error {
    constructor(readonly reason: ClashRefusal) {
        super(`the clashes refused: ${reason}`)
        this.name = "ClashRefused"
    }
}

export function isOpen(clash: Clash): boolean {
    return clash.phase === "open"
}

export function isLobby(clash: Clash): boolean {
    return isOpen(clash) || clash.phase === "locking" || clash.phase === "reopening"
}

export function potOf(clash: Clash): number {
    return clash.players.reduce((sum, player) => sum + player.stake.length, 0)
}

export function isOver(clash: Clash): boolean {
    return clash.phase === "finished" || clash.phase === "cancelled"
}
