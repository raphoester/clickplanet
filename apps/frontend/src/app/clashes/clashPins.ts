import {type Allowance, type Clash, isOpen} from "../../backends/clashes.ts"
import type {ClashesState, Ending} from "./clashesStore.ts"
import {teamsOf} from "./clashTeams.ts"

export const BURST_MS = 5_000

export type PinLook =
    | {kind: "waiting", taken: number, seats: number}
    | {kind: "fighting", startsAt?: number}
    | {kind: "ending", winner: string, tiles?: number, endedAt?: number}

export type ClashPin = {clash: Clash, look: PinLook}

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

export function burstPlays(ending: Pick<Ending, "endedAt">, now: number): boolean {
    return ending.endedAt === undefined || now < ending.endedAt + BURST_MS
}

export type JoinFacts = {
    me: string | undefined
    country: string
    mostCountries: number
    freeJoined: number
    allowance: Allowance | undefined
    seated: boolean
}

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
