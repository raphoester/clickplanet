import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {PlaneMatch, Practice} from "../../backends/minigames.ts"
import {useMinigames} from "./minigamesStore.ts"

const practice: Practice = {game: "plane", open: true, seated: false, seats: []}

const match = {
    game: "plane", matchId: "m1", board: "earth-2", provinceId: 173,
    grid: {centre: {x: 0, y: 0, z: 1}, unit: 1, cols: 1, rows: 1, x0: 0, y0: 0, cells: [0]},
    teams: ["fr", "de"], pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], plane: 0,
    rules: {speed: 12, turnRate: 4.4, bombRadius: 4, bombs: 4, reload: 2, roundSeconds: 120, loopRecharge: 5, knockout: 6},
    owners: [1], forts: [], pads: [], time: -2.2, heard: 0, watching: false,
} satisfies PlaneMatch

const storage = new Map<string, string>()

describe("the minigames store", () => {
    beforeEach(() => {
        vi.useFakeTimers()
        vi.stubGlobal("window", {
            sessionStorage: {
                getItem: (key: string) => storage.get(key) ?? null,
                setItem: (key: string, value: string) => storage.set(key, value),
                removeItem: (key: string) => storage.delete(key),
            },
        })
        storage.clear()
        useMinigames.getState().close()
    })

    afterEach(() => {
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    it("says the match ended when the stream comes back without the match", () => {
        const {take} = useMinigames.getState()
        take({kind: "match", match})

        take({kind: "noMatch"})

        expect(useMinigames.getState().cut).toBe(true)
    })

    it("keeps playing when the stream comes back with the match", () => {
        const {take} = useMinigames.getState()
        take({kind: "match", match})

        take({kind: "practice", practice})
        vi.advanceTimersByTime(5_000)
        expect(useMinigames.getState().cut).toBe(false)
        expect(storage.get("clickplanet-minigame-playing")).toBe("m1")
        take({kind: "match", match})

        expect(useMinigames.getState().cut).toBe(false)
        expect(useMinigames.getState().match?.matchId).toBe("m1")
    })

    it("says the match ended after a reload that finds no match", () => {
        storage.set("clickplanet-minigame-playing", "m1")

        useMinigames.getState().take({kind: "noMatch"})

        expect(useMinigames.getState().cut).toBe(true)
        expect(storage.has("clickplanet-minigame-playing")).toBe(false)
    })

    it("keeps the result when the pilot stream reopens after the match", () => {
        const {take} = useMinigames.getState()
        take({kind: "match", match})
        take({kind: "over", over: {matchId: match.matchId, standings: []}})
        take({kind: "noMatch"})
        expect(useMinigames.getState().cut).toBe(false)
    })

    it("says the match ended at once when the server calls it off", () => {
        storage.set("clickplanet-minigame-playing", "m1")
        const {take} = useMinigames.getState()
        take({kind: "match", match})

        take({kind: "calledOff", matchId: "m1"})

        expect(useMinigames.getState().cut).toBe(true)
        expect(useMinigames.getState().over).toBeUndefined()
        expect(storage.has("clickplanet-minigame-playing")).toBe(false)
    })

    it("owes a reload no word of a match it only watched", () => {
        useMinigames.getState().take({kind: "match", match: {...match, watching: true}})

        expect(storage.has("clickplanet-minigame-playing")).toBe(false)
        expect(useMinigames.getState().match?.watching).toBe(true)
    })

    it("ignores a call-off of another match", () => {
        const {take} = useMinigames.getState()
        take({kind: "match", match})

        take({kind: "calledOff", matchId: "m0"})

        expect(useMinigames.getState().cut).toBe(false)
    })

    it("hands the ticks heard before a listener to the first listener", () => {
        const {take, listenForTicks} = useMinigames.getState()
        take({kind: "match", match})
        take({kind: "tick", tick: {game: "plane", time: 0, ack: 0, planes: [], events: [], watchers: 0}})
        const heard: number[] = []

        listenForTicks((tick) => heard.push(tick.time))
        take({kind: "tick", tick: {game: "plane", time: 1 / 30, ack: 1, planes: [], events: [], watchers: 0}})

        expect(heard).toEqual([0, 1 / 30])
    })

    it("keeps each game's room apart: the loop room never shows as the plane's", () => {
        const {take} = useMinigames.getState()
        take({kind: "practice", practice: {...practice, seated: true}})
        take({kind: "practice", practice: {game: "loop", open: true, seated: false, seats: []}})

        expect(useMinigames.getState().practice?.seated).toBe(true)
        expect(useMinigames.getState().rooms.plane?.seated).toBe(true)
        expect(useMinigames.getState().rooms.loop?.seated).toBe(false)
    })
})
