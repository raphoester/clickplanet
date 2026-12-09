import {describe, expect, it} from "vitest"
import {addMessages, countRunes, startsGroup} from "@clickplanet/ui/chat/chatLog.ts"
import {lineOf} from "./chatLine.ts"

function said(id: string, sentAt: number, guest = "ada") {
    return lineOf({id, sentAt, guest, name: guest, text: id, mine: false})
}

describe("the room's log, on the shared chat's arithmetic", () => {
    it("adds what the log has not got, oldest first", () => {
        const log = [said("a", 1), said("c", 3)]
        expect(addMessages(log, [said("b", 2), said("c", 3)]).map((m) => m.id)).toEqual(["a", "b", "c"])
    })

    it("keeps the same log when nothing is new", () => {
        const log = [said("a", 1)]
        expect(addMessages(log, [said("a", 1)])).toBe(log)
    })

    it("opens a group on a new sender or after a pause", () => {
        expect(startsGroup(undefined, said("a", 0))).toBe(true)
        expect(startsGroup(said("a", 0), said("b", 1000))).toBe(false)
        expect(startsGroup(said("a", 0), said("b", 1000, "bo"))).toBe(true)
        expect(startsGroup(said("a", 0), said("b", 5 * 60_000))).toBe(true)
    })

    it("counts an emoji as one, as the server does", () => {
        expect(countRunes("🌍🌍")).toBe(2)
    })
})
