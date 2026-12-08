import {describe, expect, it} from "vitest"
import {AWAY_MS, awayFrom, lastSeenOf} from "./away.ts"

describe("lastSeenOf", () => {
    it("reads what the page kept", () => {
        expect(lastSeenOf(JSON.stringify({at: 1000, flag: "fr"}))).toEqual({at: 1000, flag: "fr"})
    })

    it("reads nothing kept, broken or with no flag as never seen", () => {
        expect(lastSeenOf(null)).toBeUndefined()
        expect(lastSeenOf("{")).toBeUndefined()
        expect(lastSeenOf(JSON.stringify({at: 1000, flag: ""}))).toBeUndefined()
        expect(lastSeenOf(JSON.stringify({at: "1000", flag: "fr"}))).toBeUndefined()
    })
})

describe("awayFrom", () => {
    const seen = {at: 1_000_000, flag: "fr"}

    it("is a return once the page was closed or hidden long enough", () => {
        expect(awayFrom(seen, seen.at + AWAY_MS)).toEqual(seen)
        expect(awayFrom(seen, seen.at + AWAY_MS - 1)).toBeUndefined()
    })

    it("is no return on a first visit", () => {
        expect(awayFrom(undefined, seen.at)).toBeUndefined()
    })
})
