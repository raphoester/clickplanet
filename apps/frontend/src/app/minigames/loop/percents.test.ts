import {describe, expect, it} from "vitest"
import {apartPercents} from "./percents.ts"

describe("apartPercents", () => {
    it("gives every row of a card the same decimals", () => {
        expect(apartPercents([78, 70], 1000)).toEqual(["7.8%", "7.0%"])
    })

    it("shows whole percents when no share is under 10%", () => {
        expect(apartPercents([400, 300], 1000)).toEqual(["40%", "30%"])
    })

    it("adds decimals until different lands read differently", () => {
        expect(apartPercents([401, 399], 1000)).toEqual(["40.1%", "39.9%"])
    })

    it("shows equal lands alike", () => {
        expect(apartPercents([121, 121], 1000)).toEqual(["12%", "12%"])
    })
})
