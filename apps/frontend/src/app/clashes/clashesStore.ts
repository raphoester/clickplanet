import {create} from "zustand"
import type {Key} from "../../i18n/translator.ts"
import {
    type Allowance,
    type Award,
    type CancelReason,
    type EndedClash,
    type Gift,
    isOver,
    type Clash,
    type ClashFact,
    type ClashPlayer,
    type ClashRefusal,
    type ClashRules,
    type Outcome,
    type StopReason,
} from "../../backends/clashes.ts"

// awards: the tiles each winner took, when the server told them (an end read after it happened).
export type BattleResult = {ranking: string[], outcomes: Outcome[], gifts: Gift[], awards?: Award[]}

export type ShortBet = {count: number, held: number}

// A clash whose winner is known, for its pin on the map: the clash as it ended, the 1st country, and once it finished
// the tiles that moved (the gifts, as the chat line counts them) and when.
export type Ending = {clash: Clash, winner: string, tiles?: number, endedAt?: number}

// Why the caller's room closed: the server's cancel, or the caller sent out of a clash that goes on.
export type ClosedReason = CancelReason | "kicked" | "flagChanged"

// What the place says over a clash action that failed: the server's refusal, or no answer at all.
export type ClashNotice = ClashRefusal | "failed"

const CLOSED_HEAD: Partial<Record<ClosedReason, Key>> = {kicked: "clashes.kickedOut", flagChanged: "clashes.youLeft"}

// The stamp a closed room shows: kicked out, left, or called off.
export function closedHead(reason: ClosedReason): Key {
    return CLOSED_HEAD[reason] ?? "clashes.calledOff"
}

// Why the caller's clash ended, if it did. A clash's match cut short ends the clash with every bet kept: the server
// called the match off, or a restart lost it. Its cancel comes a moment later, with its reason. A match gone because it
// ended is no cut: a player back after the match finds it gone, and its clash settling or settled.
export function endedAs(state: ClashesState, matchCut: boolean): ClosedReason | undefined {
    const {mine} = state
    if (mine === undefined) return undefined
    const closed = state.closed[mine]
    if (closed !== undefined || !matchCut) return closed
    const phase = state.clashes[mine]?.phase
    return phase === "settling" || phase === "finished" || state.results[mine] !== undefined ? undefined : "unknown"
}

// The caller's clash whose end card is up: its result, or a cancel (a player sent out of a clash that goes on saw no
// end). The server keeps the mark, for every device of the caller.
export function endShown(state: ClashesState): string | undefined {
    const {mine} = state
    if (mine === undefined) return undefined
    const closed = state.closed[mine]
    return state.results[mine] || (closed && closed !== "kicked" && closed !== "flagChanged") ? mine : undefined
}

export type ClashesState = {
    // The caller's account: a fact about it seats or unseats the caller.
    me: string | undefined
    rules: ClashRules | undefined
    clashes: Readonly<Record<string, Clash>>
    // The clash the caller sits in, or the one whose end it has not seen yet.
    mine: string | undefined
    // When each player's bet last changed, by `${clash} ${account}`: the room flashes it.
    flashes: Readonly<Record<string, number>>
    shorts: Readonly<Record<string, ShortBet>>
    results: Readonly<Record<string, BattleResult>>
    // The rooms closed on the caller, until it saw why.
    closed: Readonly<Record<string, ClosedReason>>
    // Why each clash's last locking stopped, until it locks again.
    stops: Readonly<Record<string, StopReason>>
    // Every clash whose winner is known, until its pin's burst is over (forget).
    endings: Readonly<Record<string, Ending>>
    refused: ClashNotice | undefined
    // Counts the times the page must read the clashes again: a gap in a clash's versions, or a stream that reopened.
    rereads: number
    // Counts the times the stream opened: each time, the ends the page missed are read again.
    lives: number
    // The caller's ends whose result it has not seen, on any device, the newest first: each shows when the caller sits
    // nowhere.
    backlog: readonly EndedClash[]
    // The end from the backlog that shows now.
    showing: EndedClash | undefined
    allowance: Allowance | undefined
    listed: boolean
    pending: readonly ClashFact[]
    setMe: (me: string | undefined) => void
    setRules: (rules: ClashRules) => void
    list: (clashes: Clash[]) => void
    setMine: (clash: Clash | undefined) => void
    take: (fact: ClashFact) => void
    refuse: (refusal: ClashNotice | undefined) => void
    // The caller's ends the server listed, the newest first.
    arrive: (ended: readonly EndedClash[]) => void
    setAllowance: (allowance: Allowance) => void
    // The caller saw its clash's end: the page lets it go.
    dismiss: () => void
    // A clash's pin played its end: the page lets it go.
    forget: (clashId: string) => void
}

export function flashKey(clash: string, account: string): string {
    return `${clash} ${account}`
}

const INITIAL = {
    me: undefined,
    rules: undefined,
    clashes: {},
    mine: undefined,
    flashes: {},
    shorts: {},
    results: {},
    closed: {},
    stops: {},
    endings: {},
    refused: undefined,
    rereads: 0,
    lives: 0,
    backlog: [],
    showing: undefined,
    allowance: undefined,
    listed: false,
    pending: [],
}

export const useClashes = create<ClashesState>()((set, get) => ({
    ...INITIAL,
    setMe: (me) => set({me}),
    setRules: (rules) => set({rules}),
    list: (listed) => {
        const {clashes, mine, pending} = get()
        const next: Record<string, Clash> = {}
        for (const clash of listed) next[clash.id] = newer(clashes[clash.id], clash)
        if (mine !== undefined && clashes[mine] && !next[mine]) next[mine] = clashes[mine]
        set({clashes: next, listed: true, pending: []})
        for (const fact of pending) get().take(fact)
    },
    setMine: (clash) => {
        const {clashes, mine, results, closed, showing} = get()
        if (clash) {
            // A clash the caller sits in comes before an old end: that end shows again after it.
            const back = showing !== undefined && showing.clash.id === mine && mine !== clash.id ? putBack(get(), showing) : {}
            set({...back, clashes: {...(back.clashes ?? clashes), [clash.id]: newer(clashes[clash.id], clash)}, mine: clash.id})
            return
        }
        // The server seats the caller nowhere: an end it has not seen yet stays until it is seen.
        if (mine !== undefined && (results[mine] || closed[mine])) return
        set({mine: undefined})
        set(advanced(get()))
    },
    take: (fact) => {
        if (fact.kind === "live") {
            set(({rereads, lives}) => ({rereads: rereads + 1, lives: lives + 1}))
            return
        }
        if (fact.kind === "opened") {
            const {clashes, me} = get()
            set({
                clashes: {...clashes, [fact.clash.id]: newer(clashes[fact.clash.id], fact.clash)},
                ...(fact.clash.organiser === me ? {mine: fact.clash.id} : {}),
            })
            return
        }
        const state = get()
        const clash = state.clashes[fact.clashId]
        if (!clash) {
            if (!state.listed) set({pending: [...state.pending, fact]})
            else if (fact.kind !== "finished" && fact.kind !== "cancelled") set({rereads: state.rereads + 1})
            return
        }
        // One version can tell several facts (a player left, the locking stopped, the ready marks cleared), and a
        // clash read at that version already holds them: each fact applies again without changing anything.
        if (fact.version < clash.version) return
        const gap = fact.version > clash.version + 1
        set(applied(state, clash, fact))
        if (gap) set(({rereads}) => ({rereads: rereads + 1}))
        set(advanced(get()))
    },
    refuse: (refused) => set({refused}),
    arrive: (ended) => {
        const {backlog, mine} = get()
        const known = new Set([...backlog.map((end) => end.clash.id), ...(mine === undefined ? [] : [mine])])
        const fresh = ended.filter((end) => !known.has(end.clash.id))
        if (fresh.length === 0) return
        set({backlog: [...backlog, ...fresh]})
        set(advanced(get()))
    },
    setAllowance: (allowance) => set({allowance}),
    dismiss: () => {
        const {mine, clashes, results, closed} = get()
        if (mine === undefined) return
        const clash = clashes[mine]
        const rest = {...clashes}
        if (clash && isOver(clash)) delete rest[mine]
        // A player sent out of a clash may come back into another, or this one if it was not kicked.
        const seen = {...results}, told = {...closed}
        delete seen[mine]
        delete told[mine]
        set({mine: undefined, clashes: rest, results: seen, closed: told, showing: undefined})
        set(advanced(get()))
    },
    forget: (clashId) => {
        const {endings} = get()
        if (!(clashId in endings)) return
        const rest = {...endings}
        delete rest[clashId]
        set({endings: rest})
    },
}))

// The next end of the backlog shows, as a live end does: the caller's clash with its result or why it was called off.
function advanced(state: ClashesState): Partial<ClashesState> {
    const [next, ...rest] = state.backlog
    if (state.mine !== undefined || next === undefined) return {}
    const id = next.clash.id
    const shown: Partial<ClashesState> = {backlog: rest, showing: next, mine: id, clashes: {...state.clashes, [id]: next.clash}}
    if (next.kind === "cancelled") return {...shown, closed: {...state.closed, [id]: next.reason}}
    const {ranking, outcomes, gifts, awards} = next
    return {...shown, results: {...state.results, [id]: {ranking, outcomes, gifts, awards}}}
}

// The end that showed goes back to the backlog's head, unseen.
function putBack(state: ClashesState, end: EndedClash): Partial<ClashesState> {
    const id = end.clash.id
    const clashes = {...state.clashes}, results = {...state.results}, closed = {...state.closed}
    delete clashes[id]
    delete results[id]
    delete closed[id]
    return {backlog: [end, ...state.backlog], showing: undefined, clashes, results, closed}
}

type Applied = Partial<Pick<ClashesState, "clashes" | "mine" | "flashes" | "shorts" | "results" | "closed" | "stops" | "endings">>

function applied(state: ClashesState, clash: Clash, fact: Exclude<ClashFact, {kind: "live" | "opened"}>): Applied {
    const {me} = state
    const mine = state.mine === clash.id
    const next: Clash = {...clash, version: fact.version}
    const out: Applied = {}
    const player = (accountId: string, change: (p: ClashPlayer) => ClashPlayer) => {
        next.players = next.players.map((p) => p.accountId === accountId ? change(p) : p)
    }
    switch (fact.kind) {
        case "joined":
            if (!next.players.some((p) => p.accountId === fact.accountId)) {
                next.players = [...next.players, {
                    accountId: fact.accountId, country: fact.country, bet: {epicentre: 0, count: 0}, ready: false, short: false, stake: [],
                    level: fact.level,
                }]
            }
            if (fact.accountId === me) out.mine = clash.id
            break
        case "left":
        case "kicked":
            next.players = next.players.filter((p) => p.accountId !== fact.accountId)
            if (fact.kind === "kicked" && !next.kicked.includes(fact.accountId)) next.kicked = [...next.kicked, fact.accountId]
            if (fact.accountId === me && mine) {
                // Sent out, the caller sees a card saying why; leaving by choice goes back to the list.
                if (fact.kind === "kicked") out.closed = {...state.closed, [clash.id]: "kicked"}
                else if (fact.reason === "flagChanged") out.closed = {...state.closed, [clash.id]: "flagChanged"}
                else out.mine = undefined
            }
            break
        case "betChanged": {
            const was = clash.players.find((p) => p.accountId === fact.accountId)
            player(fact.accountId, (p) => ({...p, bet: fact.bet, short: fact.short, stake: fact.stake}))
            const told = fact.version === clash.version && was?.bet.epicentre === fact.bet.epicentre && was.bet.count === fact.bet.count
            if (!told) out.flashes = {...state.flashes, [flashKey(clash.id, fact.accountId)]: Date.now()}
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
            delete stops[clash.id]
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
            out.shorts = {...state.shorts, [flashKey(clash.id, fact.accountId)]: {count: fact.count, held: fact.held}}
            break
        case "stopped":
            next.phase = "reopening"
            out.stops = {...state.stops, [clash.id]: fact.reason}
            break
        case "reopened":
            next.phase = "open"
            break
        case "started":
            next.phase = "playing"
            break
        case "settling":
            next.phase = "settling"
            if (fact.ranking.length > 0 && !state.endings[clash.id]) {
                out.endings = {...state.endings, [clash.id]: {clash: next, winner: fact.ranking[0]}}
            }
            break
        case "cancelling":
            next.phase = "cancelling"
            out.endings = without(state.endings, clash.id)
            break
        case "finished":
            next.phase = "finished"
            out.results = {...state.results, [clash.id]: {ranking: fact.ranking, outcomes: fact.outcomes, gifts: fact.gifts}}
            if (fact.ranking.length > 0 && state.endings[clash.id]?.endedAt === undefined) {
                const tiles = fact.gifts.reduce((sum, gift) => sum + gift.tiles, 0)
                out.endings = {...state.endings, [clash.id]: {clash: next, winner: fact.ranking[0], tiles, endedAt: Date.now()}}
            }
            break
        case "cancelled":
            next.phase = "cancelled"
            out.closed = {...state.closed, [clash.id]: fact.reason}
            out.endings = without(state.endings, clash.id)
            break
    }
    const clashes = {...state.clashes, [clash.id]: next}
    const stillMine = "mine" in out ? out.mine : state.mine
    if (isOver(next) && stillMine !== clash.id) delete clashes[clash.id]
    out.clashes = clashes
    return out
}

function without<T>(record: Readonly<Record<string, T>>, key: string): Readonly<Record<string, T>> {
    if (!(key in record)) return record
    const rest = {...record}
    delete rest[key]
    return rest
}

function newer(known: Clash | undefined, read: Clash): Clash {
    return known && known.version > read.version ? known : read
}

// The open clashes others may join, the newest first.
export function openClashes(state: Pick<ClashesState, "clashes">): Clash[] {
    return newestFirst(Object.values(state.clashes).filter((clash) => clash.phase === "open"))
}

// A clash whose countries fight now: locked until its match starts, then its match. Anyone may watch it.
export function isFighting(clash: Clash): boolean {
    return clash.phase === "locked" || clash.phase === "playing"
}

// The clashes the list shows: the open ones to join, the newest first, then the fighting ones to watch.
export function listedClashes(state: Pick<ClashesState, "clashes">): Clash[] {
    return [...openClashes(state), ...newestFirst(Object.values(state.clashes).filter(isFighting))]
}

function newestFirst(clashes: Clash[]): Clash[] {
    return clashes.sort((a, b) => b.openedAt - a.openedAt || a.id.localeCompare(b.id))
}

export function myClash(state: Pick<ClashesState, "clashes" | "mine">): Clash | undefined {
    return state.mine === undefined ? undefined : state.clashes[state.mine]
}

// Closing the end card lets the clash go once its result is known, and says so; before it, the room shows the ranking
// when it comes.
export function closeBattle(): boolean {
    const state = useClashes.getState()
    if (state.mine === undefined || !state.results[state.mine]) return false
    state.dismiss()
    return true
}
