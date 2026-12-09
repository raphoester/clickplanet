import {describe, expect, it} from "vitest"
import type {Match} from "./match.ts"
import {afterGone, overdue, OVERDUE_MS} from "./resync.ts"

const ENDS_AT = new Date("2026-12-09T10:00:00Z")

function match(phase: Match["phase"], endsAt: Date | undefined = ENDS_AT): Match {
    return {phase, endsAt} as Match
}

describe("overdue", () => {
    it("is a playing match whose clock sat at 0:00 with no end told", () => {
        expect(overdue(match("playing"), ENDS_AT.getTime() + OVERDUE_MS)).toBe(true)
    })

    it("is not one that still has time, nor one that just reached 0:00", () => {
        expect(overdue(match("playing"), ENDS_AT.getTime() - 1)).toBe(false)
        expect(overdue(match("playing"), ENDS_AT.getTime() + OVERDUE_MS - 1)).toBe(false)
    })

    it("is not a match that ended, nor a room counting down", () => {
        expect(overdue(match("ended"), ENDS_AT.getTime() + 60_000)).toBe(false)
        expect(overdue(match("countdown", undefined), ENDS_AT.getTime() + 60_000)).toBe(false)
    })
})

describe("afterGone", () => {
    it("goes home when the guest is in no room", () => {
        expect(afterGone("m", undefined)).toEqual({kind: "home"})
    })

    it("goes to the room the guest is in now", () => {
        expect(afterGone("m", "n")).toEqual({kind: "match", id: "n"})
    })

    it("goes home when the server still names the room that is gone", () => {
        expect(afterGone("m", "m")).toEqual({kind: "home"})
    })
})
