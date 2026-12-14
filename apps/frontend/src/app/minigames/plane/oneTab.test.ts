import {describe, expect, it} from "vitest"
import {supersedes} from "./oneTab.ts"

describe("supersedes", () => {
    const mine = {matchId: "m", at: 1_000, tab: "b"}

    it("gives the match to the later claim", () => {
        expect(supersedes({matchId: "m", at: 1_001, tab: "a"}, mine)).toBe(true)
        expect(supersedes({matchId: "m", at: 999, tab: "z"}, mine)).toBe(false)
    })

    it("breaks a tie by the tabs' ids, the same way in both tabs", () => {
        const theirs = {matchId: "m", at: 1_000, tab: "c"}
        expect(supersedes(theirs, mine)).toBe(true)
        expect(supersedes(mine, theirs)).toBe(false)
    })

    it("leaves another match alone", () => {
        expect(supersedes({matchId: "other", at: 2_000, tab: "z"}, mine)).toBe(false)
    })
})
