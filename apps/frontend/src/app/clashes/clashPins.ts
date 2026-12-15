import {type Allowance, type Clash, isOpen} from "../../backends/clashes.ts"
import type {ClashesState, Ending} from "./clashesStore.ts"
import {teamsOf} from "./clashTeams.ts"

// How long a finished clash's pin plays its burst before it goes.
export const BURST_MS = 5_000

// What a clash's pin shows, one colour each: gold while it waits for players, with the seats taken; red while it is
// fought, from the lock to the result; the winner's flag once the result is known, and its burst once the tiles moved.
export type PinLook =
    | {kind: "waiting", taken: number, seats: number}
    | {kind: "fighting", startsAt?: number}
    | {kind: "ending", winner: string, tiles?: number, endedAt?: number}

export type ClashPin = {clash: Clash, look: PinLook}

// A clash's look on the map, or none: a called-off clash's pin just goes.
export function lookOf(clash: Clash, mostCountries: number, ending: Ending | undefined): PinLook | undefined {
    if (ending) return {kind: "ending", winner: ending.winner, tiles: ending.tiles, endedAt: ending.endedAt}
    switch (clash.phase) {
        case "open":
        case "locking":
        case "reopening":
            return {kind: "waiting", taken: clash.players.length, seats: clash.teamSize * mostCountries}
        case "locked":
        case "playing":
        case "settling":
            return {kind: "fighting", startsAt: clash.startsAt}
        default:
            return undefined
    }
}

// Every clash's pin on the board the page draws, the oldest first so the newest stands on top: the clashes going on, and
// the ended ones while their burst plays. The caller's own clash has its room, and no pin.
export function pinsOf(state: Pick<ClashesState, "clashes" | "endings" | "mine">, board: string | undefined, mostCountries: number, now: number): ClashPin[] {
    const pins = new Map<string, ClashPin>()
    const onBoard = (clash: Clash) => board !== undefined && clash.board === board && clash.id !== state.mine
    for (const clash of Object.values(state.clashes)) {
        if (!onBoard(clash)) continue
        const look = lookOf(clash, mostCountries, state.endings[clash.id])
        if (look) pins.set(clash.id, {clash, look})
    }
    for (const [id, ending] of Object.entries(state.endings)) {
        if (pins.has(id) || !onBoard(ending.clash) || !burstPlays(ending, now)) continue
        pins.set(id, {clash: ending.clash, look: lookOf(ending.clash, mostCountries, ending)!})
    }
    return [...pins.values()].sort((a, b) => a.clash.openedAt - b.clash.openedAt || a.clash.id.localeCompare(b.clash.id))
}

// An ending's pin stays while its winner is known and, once the tiles moved, until its burst is over.
export function burstPlays(ending: Pick<Ending, "endedAt">, now: number): boolean {
    return ending.endedAt === undefined || now < ending.endedAt + BURST_MS
}

export type JoinFacts = {
    me: string | undefined
    // The page's flag: the seat's country. None before a pledge.
    country: string
    mostCountries: number
    freeJoined: number
    allowance: Allowance | undefined
    // The caller sits in a clash that is not over.
    seated: boolean
}

// Whether the server would take the caller's Join, as the list decides (ClashesPlace's poster): the clash waits for
// players, the caller is signed in with a flag, sits in no clash, was not kicked from it, has joins left today, and its
// country has a free seat or may still come in. Unlike the list, a day's count not read yet shows no Join.
export function joinable(clash: Clash, facts: JoinFacts): boolean {
    const {me, country, mostCountries, freeJoined, allowance, seated} = facts
    if (!isOpen(clash) || me === undefined || country === "" || seated) return false
    if (clash.kicked.includes(me) || clash.players.some((player) => player.accountId === me)) return false
    if (allowance === undefined || allowance.joined >= freeJoined) return false
    const teams = teamsOf(clash, country)
    const own = teams.find((team) => team.country === country)
    if (own) return own.players.length < clash.teamSize
    return teams.length < mostCountries
}
