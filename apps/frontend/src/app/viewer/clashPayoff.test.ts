import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {type Payoff, payoffLegs, popPlace, schedulePayoff} from "./clashPayoff.ts"

const POSITIONS = new Float32Array([
    1, 0, 0,
    0.99, 0.1, 0,
    0.99, 0, 0.1,
    -1, 0, 0,
    -0.99, 0.1, 0,
])

const WIDE = Math.PI / 4
const NARROW = 0.02

const payoff = (tiles: Payoff["tiles"], delta: number, me = "me"): Payoff => ({winner: "fr", tiles, delta, me})

describe("a payoff while the map wakes", () => {
    beforeEach(() => vi.useFakeTimers())
    afterEach(() => vi.useRealTimers())

    it("waits for the stake before starting the wave and timing the pop", () => {
        let fresh = false
        const rise = vi.fn(() => 1.6), release = vi.fn()
        const stop = schedulePayoff(() => fresh ? rise() : undefined, release)
        vi.advanceTimersByTime(900)
        expect(release).not.toHaveBeenCalled()
        fresh = true
        vi.advanceTimersByTime(100)
        expect(rise).toHaveBeenCalledOnce()
        vi.advanceTimersByTime(1_599)
        expect(release).not.toHaveBeenCalled()
        vi.advanceTimersByTime(1)
        stop()
        expect(release).toHaveBeenCalledOnce()
        expect(rise).toHaveBeenCalledOnce()
    })

    it("cancels a pending flight when the screen closes", () => {
        const play = vi.fn(() => undefined), release = vi.fn()
        const stop = schedulePayoff(play, release)
        stop()
        vi.advanceTimersByTime(11_000)
        expect(play).toHaveBeenCalledOnce()
        expect(release).toHaveBeenCalledOnce()
    })

    it("releases announcements even if the map stays offline", () => {
        const release = vi.fn()
        schedulePayoff(() => undefined, release)
        vi.advanceTimersByTime(10_000)
        expect(release).toHaveBeenCalledOnce()
    })
})

describe("payoffLegs", () => {
    it("turns bets near each other in one stop", () => {
        const legs = payoffLegs(payoff([{tile: 1, from: "de", account: "a"}, {tile: 2, from: "it", account: "b"}], 2), POSITIONS, WIDE)

        expect(legs).toEqual([{tiles: [1, 2], centre: expect.any(Number), delta: 2}])
    })

    it("visits far bets each in turn, the player's own lost bet first, its loss rising there", () => {
        const legs = payoffLegs(payoff([
            {tile: 1, from: "de", account: "rival"},
            {tile: 2, from: "de", account: "rival"},
            {tile: 4, from: "de", account: "me"},
        ], -1), POSITIONS, WIDE)

        expect(legs).toEqual([{tiles: [4], centre: 4, delta: -1}, {tiles: [1, 2], centre: expect.any(Number), delta: 0}])
    })

    it("raises no loss where none of the player's tiles turn", () => {
        const legs = payoffLegs(payoff([{tile: 1, from: "de", account: "ally"}], -3), POSITIONS, WIDE)

        expect(legs.map(({delta}) => delta)).toEqual([0])
    })

    it("has no stop when nothing turns", () => {
        expect(payoffLegs(payoff([], 5), POSITIONS, WIDE)).toEqual([])
    })

    it("cuts a bet wider than one look, the player's own tiles first and the loss rising on one of them", () => {
        const legs = payoffLegs(payoff([
            {tile: 1, from: "de", account: "rival"},
            {tile: 2, from: "fr", account: "me"},
            {tile: 3, from: "fr", account: "me"},
        ], -2), POSITIONS, NARROW)

        expect(legs).toEqual([
            {tiles: [2], centre: 2, delta: -2},
            {tiles: [3], centre: 3, delta: 0},
            {tiles: [1], centre: 1, delta: 0},
        ])
    })

    it("turns from the tile nearest the stop's middle", () => {
        const legs = payoffLegs(payoff([{tile: 2, from: "de", account: "a"}, {tile: 1, from: "de", account: "a"}, {tile: 3, from: "de", account: "a"}], 3), POSITIONS, WIDE)

        expect(legs[0].centre).toBe(1)
    })
})

describe("popPlace", () => {
    const size = {width: 1280, height: 800}
    const room = {left: 100, top: 80, right: 1280, bottom: 640}

    it("stands over its tile when the tile is in the room", () => {
        expect(popPlace({x: 0, y: 0}, size, room)).toEqual({x: 640, y: 400})
    })

    it("keeps the words under the top bar and clear of the menu, for a tile near the screen's top left", () => {
        expect(popPlace({x: -1, y: 1}, size, room)).toEqual({x: 140, y: 180})
    })

    it("still shows a gain whose tile is off the screen, at the room's edge", () => {
        expect(popPlace({x: 1.5, y: -1.5}, size, room)).toEqual({x: 1240, y: 600})
    })
})
