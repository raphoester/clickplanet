import {create} from "zustand"
import {
    type CancelReason,
    type Gift,
    isOver,
    type Lobby,
    type LobbyFact,
    type LobbyPlayer,
    type LobbyRefusal,
    type LobbyRules,
    type Outcome,
    type StopReason,
} from "../../backends/lobbies.ts"

export type BattleResult = {ranking: string[], outcomes: Outcome[], gifts: Gift[]}

export type ShortBet = {count: number, held: number}

// Why the caller's room closed: the server's cancel, or the caller sent out of a lobby that goes on.
export type ClosedReason = CancelReason | "kicked" | "flagChanged"

export type LobbiesState = {
    // The caller's account: a fact about it seats or unseats the caller.
    me: string | undefined
    rules: LobbyRules | undefined
    lobbies: Readonly<Record<string, Lobby>>
    // The lobby the caller sits in, or the one whose end it has not seen yet.
    mine: string | undefined
    // When each player's bet last changed, by `${lobby} ${account}`: the room flashes it.
    flashes: Readonly<Record<string, number>>
    shorts: Readonly<Record<string, ShortBet>>
    results: Readonly<Record<string, BattleResult>>
    // The rooms closed on the caller, until it saw why.
    closed: Readonly<Record<string, ClosedReason>>
    // Why each lobby's last locking stopped, until it locks again.
    stops: Readonly<Record<string, StopReason>>
    refused: LobbyRefusal | undefined
    // Counts the times the page must read the lobbies again: a gap in a lobby's versions, or a stream that reopened.
    rereads: number
    listed: boolean
    pending: readonly LobbyFact[]
    setMe: (me: string | undefined) => void
    setRules: (rules: LobbyRules) => void
    list: (lobbies: Lobby[]) => void
    setMine: (lobby: Lobby | undefined) => void
    take: (fact: LobbyFact) => void
    refuse: (refusal: LobbyRefusal | undefined) => void
    // The caller saw its lobby's end: the page lets it go.
    dismiss: () => void
}

export function flashKey(lobby: string, account: string): string {
    return `${lobby} ${account}`
}

const INITIAL = {
    me: undefined,
    rules: undefined,
    lobbies: {},
    mine: undefined,
    flashes: {},
    shorts: {},
    results: {},
    closed: {},
    stops: {},
    refused: undefined,
    rereads: 0,
    listed: false,
    pending: [],
}

export const useLobbies = create<LobbiesState>()((set, get) => ({
    ...INITIAL,
    setMe: (me) => set({me}),
    setRules: (rules) => set({rules}),
    list: (listed) => {
        const {lobbies, mine, pending} = get()
        const next: Record<string, Lobby> = {}
        for (const lobby of listed) next[lobby.id] = newer(lobbies[lobby.id], lobby)
        if (mine !== undefined && lobbies[mine] && !next[mine]) next[mine] = lobbies[mine]
        set({lobbies: next, listed: true, pending: []})
        for (const fact of pending) get().take(fact)
    },
    setMine: (lobby) => {
        const {lobbies, mine, results, closed} = get()
        if (lobby) {
            set({lobbies: {...lobbies, [lobby.id]: newer(lobbies[lobby.id], lobby)}, mine: lobby.id})
            return
        }
        // The server seats the caller nowhere: an end it has not seen yet stays until it is seen.
        if (mine !== undefined && (results[mine] || closed[mine])) return
        set({mine: undefined})
    },
    take: (fact) => {
        if (fact.kind === "live") {
            set(({rereads}) => ({rereads: rereads + 1}))
            return
        }
        if (fact.kind === "opened") {
            const {lobbies, me} = get()
            set({
                lobbies: {...lobbies, [fact.lobby.id]: newer(lobbies[fact.lobby.id], fact.lobby)},
                ...(fact.lobby.organiser === me ? {mine: fact.lobby.id} : {}),
            })
            return
        }
        const state = get()
        const lobby = state.lobbies[fact.lobbyId]
        if (!lobby) {
            if (!state.listed) set({pending: [...state.pending, fact]})
            else if (fact.kind !== "finished" && fact.kind !== "cancelled") set({rereads: state.rereads + 1})
            return
        }
        // One version can tell several facts (a player left, the locking stopped, the ready marks cleared), and a
        // lobby read at that version already holds them: each fact applies again without changing anything.
        if (fact.version < lobby.version) return
        const gap = fact.version > lobby.version + 1
        set(applied(state, lobby, fact))
        if (gap) set(({rereads}) => ({rereads: rereads + 1}))
    },
    refuse: (refused) => set({refused}),
    dismiss: () => {
        const {mine, lobbies, results, closed} = get()
        if (mine === undefined) return
        const lobby = lobbies[mine]
        const rest = {...lobbies}
        if (lobby && isOver(lobby)) delete rest[mine]
        // A player sent out of a lobby may come back into another, or this one if it was not kicked.
        const seen = {...results}, told = {...closed}
        delete seen[mine]
        delete told[mine]
        set({mine: undefined, lobbies: rest, results: seen, closed: told})
    },
}))

type Applied = Partial<Pick<LobbiesState, "lobbies" | "mine" | "flashes" | "shorts" | "results" | "closed" | "stops">>

function applied(state: LobbiesState, lobby: Lobby, fact: Exclude<LobbyFact, {kind: "live" | "opened"}>): Applied {
    const {me} = state
    const mine = state.mine === lobby.id
    const next: Lobby = {...lobby, version: fact.version}
    const out: Applied = {}
    const player = (accountId: string, change: (p: LobbyPlayer) => LobbyPlayer) => {
        next.players = next.players.map((p) => p.accountId === accountId ? change(p) : p)
    }
    switch (fact.kind) {
        case "joined":
            if (!next.players.some((p) => p.accountId === fact.accountId)) {
                next.players = [...next.players, {accountId: fact.accountId, country: fact.country, bet: {epicentre: 0, count: 0}, ready: false, short: false, stake: []}]
            }
            if (fact.accountId === me) out.mine = lobby.id
            break
        case "left":
        case "kicked":
            next.players = next.players.filter((p) => p.accountId !== fact.accountId)
            if (fact.accountId === me && mine) {
                // Sent out, the caller sees a card saying why; leaving by choice goes back to the list.
                if (fact.kind === "kicked") out.closed = {...state.closed, [lobby.id]: "kicked"}
                else if (fact.reason === "flagChanged") out.closed = {...state.closed, [lobby.id]: "flagChanged"}
                else out.mine = undefined
            }
            break
        case "betChanged": {
            const was = lobby.players.find((p) => p.accountId === fact.accountId)
            player(fact.accountId, (p) => ({...p, bet: fact.bet, short: fact.short, stake: fact.stake}))
            const told = fact.version === lobby.version && was?.bet.epicentre === fact.bet.epicentre && was.bet.count === fact.bet.count
            if (!told) out.flashes = {...state.flashes, [flashKey(lobby.id, fact.accountId)]: Date.now()}
            break
        }
        case "readyMarked":
            player(fact.accountId, (p) => ({...p, ready: true}))
            break
        case "readyCleared":
            next.players = next.players.map((p) => ({...p, ready: false}))
            break
        case "locking": {
            next.phase = "locking"
            const stops = {...state.stops}
            delete stops[lobby.id]
            out.stops = stops
            break
        }
        case "locked":
            next.phase = "locked"
            next.startsAt = fact.startsAt
            for (const {accountId, tiles} of fact.stakes) player(accountId, (p) => ({...p, stake: tiles}))
            break
        case "short":
            next.phase = "reopening"
            player(fact.accountId, (p) => ({...p, short: true, stake: fact.stake}))
            out.shorts = {...state.shorts, [flashKey(lobby.id, fact.accountId)]: {count: fact.count, held: fact.held}}
            break
        case "stopped":
            next.phase = "reopening"
            out.stops = {...state.stops, [lobby.id]: fact.reason}
            break
        case "reopened":
            next.phase = "open"
            break
        case "started":
            next.phase = "playing"
            break
        case "settling":
            next.phase = "settling"
            break
        case "cancelling":
            next.phase = "cancelling"
            break
        case "finished":
            next.phase = "finished"
            out.results = {...state.results, [lobby.id]: {ranking: fact.ranking, outcomes: fact.outcomes, gifts: fact.gifts}}
            break
        case "cancelled":
            next.phase = "cancelled"
            out.closed = {...state.closed, [lobby.id]: fact.reason}
            break
    }
    const lobbies = {...state.lobbies, [lobby.id]: next}
    const stillMine = "mine" in out ? out.mine : state.mine
    if (isOver(next) && stillMine !== lobby.id) delete lobbies[lobby.id]
    out.lobbies = lobbies
    return out
}

function newer(known: Lobby | undefined, read: Lobby): Lobby {
    return known && known.version > read.version ? known : read
}

// The open lobbies others may join, the newest first.
export function openLobbies(state: Pick<LobbiesState, "lobbies">): Lobby[] {
    return Object.values(state.lobbies)
        .filter((lobby) => lobby.phase === "open")
        .sort((a, b) => b.openedAt - a.openedAt || a.id.localeCompare(b.id))
}

export function myLobby(state: Pick<LobbiesState, "lobbies" | "mine">): Lobby | undefined {
    return state.mine === undefined ? undefined : state.lobbies[state.mine]
}

// Closing the end card lets the lobby go once its result is known, and says so; before it, the room shows the ranking
// when it comes.
export function closeBattle(): boolean {
    const state = useLobbies.getState()
    if (state.mine === undefined || !state.results[state.mine]) return false
    state.dismiss()
    return true
}
