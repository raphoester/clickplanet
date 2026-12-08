import {describe, expect, it} from "vitest"
import {Mission} from "../backends/missions.ts"
import {coinsOf, coinsPaid} from "./coins.ts"

describe("coinsOf", () => {
    it("is the goal times the kind's rate, floored as the server floors it", () => {
        expect(coinsOf(80, {coins: 1, per: 5})).toBe(16)
        expect(coinsOf(84, {coins: 1, per: 5})).toBe(16)
        expect(coinsOf(60, {coins: 3, per: 5})).toBe(36)
        expect(coinsOf(4, {coins: 10, per: 1})).toBe(40)
    })

    it("is none for a kind that pays XP alone, or a goal too small to pay one", () => {
        expect(coinsOf(450, {coins: 0, per: 1})).toBeUndefined()
        expect(coinsOf(4, {coins: 1, per: 5})).toBeUndefined()
    })

    it("is unknown with no rate", () => {
        expect(coinsOf(60, undefined)).toBeUndefined()
    })
})

describe("coinsPaid", () => {
    const paid = (id: string, order: Mission["order"]): Mission => ({id, order, done: true, paid: true})

    it("adds up what each mission pays, and nothing for a kind with no rate", () => {
        const rates = {takeFor: {coins: 1, per: 10}, catchBoxes: {coins: 10, per: 1}}

        expect(coinsPaid([
            paid("bank", {kind: "takeFor", country: "fr", goal: 180, taken: 180}),
            paid("boxes", {kind: "catchBoxes", goal: 3, reached: 3}),
            paid("ground", {kind: "takeIn", country: "br", goal: 450, taken: 450}),
        ], rates)).toBe(48)
    })
})
