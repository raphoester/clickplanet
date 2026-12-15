import {describe, expect, it} from "vitest"
import type {Clash, ClashPlayer} from "../../backends/clashes.ts"
import {payoffOf, stageOf} from "./clashStage.ts"

function seat(accountId: string, country: string, stake: number[]): ClashPlayer {
    return {accountId, country, bet: {epicentre: stake[0] ?? 0, count: stake.length}, ready: true, short: false, stake}
}

const clash: Clash = {
    id: "c1", version: 9, organiser: "me", board: "earth-2", province: 173, centre: 40, teamSize: 2, game: "plane", phase: "playing",
    players: [seat("me", "fr", [1, 2]), seat("ally", "fr", [3]), seat("rival", "de", [7, 8, 9])], openedAt: 1_000, kicked: [],
}

describe("payoffOf", () => {
    it("turns every loser's stake to the winner, and rises the player's own tiles won", () => {
        const payoff = payoffOf(clash, {ranking: ["fr", "de"], outcomes: [{accountId: "me", won: 2, lost: 0}], gifts: []}, "me")

        expect(payoff).toEqual({
            winner: "fr",
            tiles: [{tile: 7, from: "de", account: "rival"}, {tile: 8, from: "de", account: "rival"}, {tile: 9, from: "de", account: "rival"}],
            delta: 2,
            me: "me",
        })
    })

    it("rises the tiles lost for a player on the losing side", () => {
        const payoff = payoffOf(clash, {ranking: ["de", "fr"], outcomes: [{accountId: "me", won: 0, lost: 2}], gifts: []}, "me")

        expect(payoff.tiles.map(({tile}) => tile)).toEqual([1, 2, 3])
        expect(payoff.delta).toBe(-2)
    })

    it("turns only the tiles the server says the winners took, each from its stake", () => {
        const payoff = payoffOf(clash, {
            ranking: ["fr", "de"], outcomes: [], gifts: [],
            awards: [{accountId: "me", tiles: [8]}, {accountId: "ally", tiles: [9, 42]}],
        }, "me")

        expect(payoff.tiles).toEqual([{tile: 8, from: "de", account: "rival"}, {tile: 9, from: "de", account: "rival"}])
    })
})

describe("stageOf", () => {
    it("names each bet's player and flag, for the arrows and the peek", () => {
        const stage = stageOf({clashes: {c1: clash}, mine: "c1", me: "me", closed: {}}, undefined, undefined, "fr")

        expect(stage?.bets.map(({account, country}) => [account, country])).toEqual([["me", "fr"], ["ally", "fr"], ["rival", "de"]])
    })

    it("puts the form's bet under the page's flag", () => {
        const stage = stageOf({clashes: {}, mine: undefined, me: "me", closed: {}}, {province: 12, seats: 1, count: 2}, {epicentre: 5, tiles: [5, 6]}, "it")

        expect(stage).toEqual({province: 12, bets: [{account: "me", country: "it", epicentre: 5, count: 2, tiles: [5, 6]}]})
    })

    it("shows nothing of a room closed on the player", () => {
        expect(stageOf({clashes: {c1: clash}, mine: "c1", me: "me", closed: {c1: "kicked"}}, undefined, undefined, "fr")).toBeUndefined()
    })
})
