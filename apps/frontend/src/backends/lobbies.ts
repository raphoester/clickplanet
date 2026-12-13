export type LobbyPhase =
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

export type LobbyPlayer = {
    accountId: string
    country: string
    bet: Bet
    ready: boolean
    // Its bet's tiles could not be locked at the last lock.
    short: boolean
}

export type Lobby = {
    id: string
    version: number
    organiser: string
    board: string
    province: number
    centre: number
    teamSize: number
    phase: LobbyPhase
    players: LobbyPlayer[]
    openedAt: number
    startsAt?: number
}

export type LobbyRules = {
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

export type CancelReason = "organiserLeft" | "matchLost" | "planetRefused" | "operator" | "unknown"

export type LobbyFact =
    // The stream (re)opened: what it told before is not known to be whole.
    | {kind: "live"}
    | {kind: "opened", lobby: Lobby}
    | {kind: "joined", lobbyId: string, version: number, accountId: string, country: string}
    | {kind: "left", lobbyId: string, version: number, accountId: string}
    | {kind: "kicked", lobbyId: string, version: number, accountId: string}
    | {kind: "betChanged", lobbyId: string, version: number, accountId: string, bet: Bet}
    | {kind: "readyMarked", lobbyId: string, version: number, accountId: string}
    | {kind: "readyCleared", lobbyId: string, version: number}
    | {kind: "locking", lobbyId: string, version: number}
    | {kind: "locked", lobbyId: string, version: number, startsAt: number}
    | {kind: "short", lobbyId: string, version: number, accountId: string, count: number, held: number}
    | {kind: "started", lobbyId: string, version: number, matchId: string}
    | {kind: "finished", lobbyId: string, version: number, ranking: string[], outcomes: Outcome[], gifts: Gift[]}
    | {kind: "cancelled", lobbyId: string, version: number, reason: CancelReason}

// The caller's free tiles nearest a tile, nearest first, on the board the world plays.
export type HeldTiles = {board: string, tiles: number[]}

export interface LobbiesBackend {
    follow(onFact: (fact: LobbyFact) => void): () => void

    rules(): Promise<LobbyRules>

    list(): Promise<Lobby[]>

    mine(): Promise<Lobby | undefined>

    create(province: number, teamSize: number, count: number): Promise<string>

    join(lobbyId: string): Promise<void>

    leave(lobbyId: string): Promise<void>

    setBet(lobbyId: string, bet: Bet): Promise<void>

    markReady(lobbyId: string): Promise<void>

    kick(lobbyId: string, accountId: string): Promise<void>

    lock(lobbyId: string): Promise<void>

    heldTiles(near: number): Promise<HeldTiles>
}

export type LobbyRefusal =
    | "dailyLimit"
    | "mayNotOrganise"
    | "full"
    | "kicked"
    | "notOpen"
    | "busy"
    | "noFlag"
    | "signedOut"
    | "tooFast"

export class LobbyRefused extends Error {
    constructor(readonly reason: LobbyRefusal) {
        super(`the lobbies refused: ${reason}`)
        this.name = "LobbyRefused"
    }
}

// A lobby still waiting for players: one can join, leave, bet and ready it.
export function isOpen(lobby: Lobby): boolean {
    return lobby.phase === "open"
}

// A lobby whose battle is over, for good or cancelled: the page lets it go.
export function isOver(lobby: Lobby): boolean {
    return lobby.phase === "finished" || lobby.phase === "cancelled"
}
