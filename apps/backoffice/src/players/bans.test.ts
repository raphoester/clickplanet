import {Timestamp} from "@bufbuild/protobuf"
import {describe, expect, it} from "vitest"
import {InspectPlayerResponse} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {BanLine, evidenceOf, leftOf, lengthOf, runningOf, startOf} from "./bans.ts"

const ACCOUNT = "0b7e3c1a-5d2f-4e6a-9b8c-7d6e5f4a3b2c"
const HOUR = 3_600_000
const T0 = new Date("2026-12-01T10:00:00Z")

function line(hours: number, offence: number, untilHours: number, lifted = false): BanLine {
    return {
        id: `${hours}-${lifted}`, on: {accountId: ACCOUNT}, at: new Date(T0.getTime() + hours * HOUR), lifted, offence,
        until: new Date(T0.getTime() + untilHours * HOUR), by: {kind: "jury"}, reason: "", verdict: undefined, imported: false,
    }
}

describe("a ban's length", () => {
    it("counts from the offence's first ban, not from the one that made it run longer", () => {
        const first = line(0, 1, 24)
        const longer = line(5, 1, 7 * 24)
        expect(lengthOf(startOf([longer, first], longer), longer.until)).toBe("7 days")
    })

    it("starts again after a lift, which forgets the offence", () => {
        const before = line(0, 1, 24)
        const lift = line(1, 1, 24, true)
        const again = line(30, 1, 54)
        expect(lengthOf(startOf([again, lift, before], again), again.until)).toBe("1 day")
    })

    it("reads in years, days, hours and minutes", () => {
        expect(lengthOf(T0, new Date(T0.getTime() + 100 * 365.25 * 24 * HOUR))).toBe("100 years")
        expect(lengthOf(T0, new Date(T0.getTime() + 30 * HOUR))).toBe("1 day 6 h")
        expect(lengthOf(T0, new Date(T0.getTime() + 90 * 60_000))).toBe("1 h 30 min")
        expect(leftOf(T0, new Date(T0.getTime() + 1))).toBe("ended")
    })
})

describe("the running ban", () => {
    it("is the kept ban that ends when the antibot says the ban ends", () => {
        const kept = line(0, 2, 24)
        const reading = new InspectPlayerResponse({banned: true, bannedUntil: Timestamp.fromDate(kept.until), offence: 2})
        expect(runningOf([kept], reading)).toBe(kept)
    })

    it("is none for a ban given before bans kept their cause", () => {
        const older = line(0, 1, 24)
        const reading = new InspectPlayerResponse({
            banned: true, bannedUntil: Timestamp.fromDate(new Date(T0.getTime() + 48 * HOUR)), offence: 2,
        })
        expect(runningOf([older], reading)).toBeUndefined()
    })
})

describe("a reading's evidence", () => {
    it("splits the rule from its facts", () => {
        expect(evidenceOf("rotation accounts=2 byChance=26")).toEqual({rule: "rotation", facts: [["accounts", "2"], ["byChance", "26"]]})
        expect(evidenceOf("share=0.81")).toEqual({rule: "", facts: [["share", "0.81"]]})
    })
})
