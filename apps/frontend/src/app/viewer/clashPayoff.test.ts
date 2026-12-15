import {describe, expect, it} from "vitest"
import {type Payoff, payoffLegs, popPlace} from "./clashPayoff.ts"

// Tiles 1 to 3 near the point (1, 0, 0), tiles 4 and 5 on the far side of the globe.
const POSITIONS = new Float32Array([
    1, 0, 0,
    0.99, 0.1, 0,
    0.99, 0, 0.1,
    -1, 0, 0,
    -0.99, 0.1, 0,
])

// One look takes in tiles 1 to 3, never the far side; a narrow look takes one of them only.
const WIDE = Math.PI / 4
const NARROW = 0.02

const payoff = (tiles: Payoff["tiles"], delta: number, me = "me"): Payoff => ({winner: "fr", tiles, delta, me})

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
        expect(popPlace({x: -1, y: 1}, size, room)).toEqual({x: 140, y: 170})
    })

    it("still shows a gain whose tile is off the screen, at the room's edge", () => {
        expect(popPlace({x: 1.5, y: -1.5}, size, room)).toEqual({x: 1240, y: 600})
    })
})
