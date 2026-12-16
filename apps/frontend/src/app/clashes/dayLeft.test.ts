import {describe, expect, it} from "vitest"
import {leftToday} from "./dayLeft.ts"

const rules = {freeOrganised: 3, freeJoined: 10}

describe("the day's clashes left", () => {
    it("is the free ones less the ones the server counted", () => {
        expect(leftToday(rules, {organised: 1, joined: 1, dayEndsAt: 0})).toEqual({opens: 2, joins: 9})
    })

    it("is all of them on a fresh day", () => {
        expect(leftToday(rules, {organised: 0, joined: 0, dayEndsAt: 0})).toEqual({opens: 3, joins: 10})
    })

    it("stops at 0, also when the rules lowered the free ones below the day's count", () => {
        expect(leftToday(rules, {organised: 3, joined: 10, dayEndsAt: 0})).toEqual({opens: 0, joins: 0})
        expect(leftToday({freeOrganised: 1, freeJoined: 2}, {organised: 3, joined: 5, dayEndsAt: 0})).toEqual({opens: 0, joins: 0})
    })
})
