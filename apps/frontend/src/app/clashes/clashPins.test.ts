import {beforeEach, describe, expect, it, vi} from "vitest"
import type {Clash, ClashPlayer} from "../../backends/clashes.ts"
import {BURST_MS, joinable, type JoinFacts, lookOf, pinsOf} from "./clashPins.ts"
import {useClashes} from "./clashesStore.ts"

const ME = "acc-me"

function seat(accountId: string, country: string): ClashPlayer {
    return {accountId, country, bet: {epicentre: 0, count: 0}, ready: false, short: false, stake: []}
}

function clash(id: string, extra: Partial<Clash> = {}): Clash {
    return {
        id, version: 1, organiser: "acc-org", board: "earth-2", province: 173, centre: 40, teamSize: 2, game: "plane", phase: "open",
        players: [seat("acc-org", "fr")], openedAt: 1_000, kicked: [], ...extra,
    }
}

describe("a clash's pin", () => {
    it("waits in gold with the seats taken while the clash is open or locking", () => {
        const players = [seat("acc-org", "fr"), seat("a2", "fr"), seat("a3", "de")]
        for (const phase of ["open", "locking", "reopening"] as const) {
            expect(lookOf(clash("c", {phase, players}), 4, undefined)).toEqual({kind: "waiting", taken: 3, seats: 8})
        }
    })

    it("fights from the lock to the result, with the start's time", () => {
        for (const phase of ["locked", "playing", "settling"] as const) {
            expect(lookOf(clash("c", {phase, startsAt: 5_000}), 4, undefined)).toEqual({kind: "fighting", startsAt: 5_000})
        }
    })

    it("wears the winner once the result is known, and the tiles that moved once it finished", () => {
        const ended = clash("c", {phase: "settling"})
        expect(lookOf(ended, 4, {clash: ended, winner: "pl"})).toEqual({kind: "ending", winner: "pl", tiles: undefined, endedAt: undefined})
        expect(lookOf(ended, 4, {clash: ended, winner: "pl", tiles: 375, endedAt: 9_000}))
            .toEqual({kind: "ending", winner: "pl", tiles: 375, endedAt: 9_000})
    })

    it("goes with no burst when the clash is called off", () => {
        for (const phase of ["cancelling", "cancelled", "finished", "unknown"] as const) {
            expect(lookOf(clash("c", {phase}), 4, undefined)).toBeUndefined()
        }
    })
})

describe("the pins on the map", () => {
    const state = (clashes: Clash[], extra: Partial<Parameters<typeof pinsOf>[0]> = {}) => ({
        clashes: Object.fromEntries(clashes.map((each) => [each.id, each])), endings: {}, mine: undefined, ...extra,
    })

    it("shows every clash of the page's board, the oldest first, and none of another board or the caller's own", () => {
        const pins = pinsOf(state([
            clash("new", {openedAt: 3_000}),
            clash("old", {openedAt: 1_000}),
            clash("far", {board: "earth-1"}),
            clash("own", {openedAt: 2_000}),
        ], {mine: "own"}), "earth-2", 4, 0)

        expect(pins.map((pin) => pin.clash.id)).toEqual(["old", "new"])
        expect(pinsOf(state([clash("c")]), undefined, 4, 0)).toEqual([])
    })

    it("keeps a finished clash's pin for its burst, then lets it go", () => {
        const ended = clash("c", {phase: "finished"})
        const endings = {c: {clash: ended, winner: "pl", tiles: 375, endedAt: 10_000}}

        expect(pinsOf(state([], {endings}), "earth-2", 4, 10_000 + BURST_MS - 1).map((pin) => pin.look))
            .toEqual([{kind: "ending", winner: "pl", tiles: 375, endedAt: 10_000}])
        expect(pinsOf(state([], {endings}), "earth-2", 4, 10_000 + BURST_MS)).toEqual([])
    })
})

describe("the store's endings", () => {
    beforeEach(() => {
        useClashes.setState(useClashes.getInitialState(), true)
        useClashes.getState().setMe(ME)
    })

    it("keeps the winner at the settle, the tiles moved at the finish as the chat line counts them, and none for a cancel", () => {
        vi.useFakeTimers({now: 50_000})
        const {list, take} = useClashes.getState()
        list([clash("won", {phase: "playing"}), clash("off", {phase: "playing"})])

        take({kind: "settling", clashId: "won", version: 2, ranking: ["pl", "fr"]})
        expect(useClashes.getState().endings.won?.winner).toBe("pl")
        expect(useClashes.getState().endings.won?.tiles).toBeUndefined()

        take({kind: "finished", clashId: "won", version: 3, ranking: ["pl", "fr"], outcomes: [], gifts: [
            {from: "a", to: "b", tiles: 300}, {from: "c", to: "b", tiles: 75},
        ]})
        expect(useClashes.getState().endings.won).toMatchObject({winner: "pl", tiles: 375, endedAt: 50_000})
        expect(useClashes.getState().clashes.won).toBeUndefined()

        take({kind: "settling", clashId: "off", version: 2, ranking: ["de"]})
        take({kind: "cancelled", clashId: "off", version: 3, reason: "matchLost"})
        expect(useClashes.getState().endings.off).toBeUndefined()

        useClashes.getState().forget("won")
        expect(useClashes.getState().endings).toEqual({})
        vi.useRealTimers()
    })
})

describe("the card's Join", () => {
    const facts = (extra: Partial<JoinFacts> = {}): JoinFacts => ({
        me: ME, country: "de", mostCountries: 2, freeJoined: 3, allowance: {organised: 0, joined: 1, dayEndsAt: 0}, seated: false, ...extra,
    })

    it("shows when the server would take it: a free seat or a place for the caller's country", () => {
        expect(joinable(clash("c"), facts())).toBe(true)
        expect(joinable(clash("c", {players: [seat("acc-org", "fr"), seat("a2", "de")]}), facts())).toBe(true)
    })

    it("hides for a clash that does not wait for players", () => {
        expect(joinable(clash("c", {phase: "locking"}), facts())).toBe(false)
        expect(joinable(clash("c", {phase: "playing"}), facts())).toBe(false)
    })

    it("hides for a kicked caller, a caller already in it, or one busy in another clash", () => {
        expect(joinable(clash("c", {kicked: [ME]}), facts())).toBe(false)
        expect(joinable(clash("c", {players: [seat("acc-org", "fr"), seat(ME, "de")]}), facts())).toBe(false)
        expect(joinable(clash("c"), facts({seated: true}))).toBe(false)
    })

    it("hides once today's joins are used, and until they are read", () => {
        expect(joinable(clash("c"), facts({allowance: {organised: 0, joined: 3, dayEndsAt: 0}}))).toBe(false)
        expect(joinable(clash("c"), facts({allowance: undefined}))).toBe(false)
    })

    it("hides when the caller's country is full, or no place is left for it", () => {
        expect(joinable(clash("c", {players: [seat("acc-org", "fr"), seat("a2", "de"), seat("a3", "de")]}), facts())).toBe(false)
        expect(joinable(clash("c", {players: [seat("acc-org", "fr"), seat("a2", "it")]}), facts())).toBe(false)
    })

    it("hides for a guest with no account or a caller with no flag", () => {
        expect(joinable(clash("c"), facts({me: undefined}))).toBe(false)
        expect(joinable(clash("c"), facts({country: ""}))).toBe(false)
    })
})
