import {describe, expect, it} from "vitest"
import {FakeCrowd} from "./fakeCrowd.ts"

describe("the fake crowd", () => {
    it("names every player once, some with a title worn, some guests", () => {
        const crowd = new FakeCrowd()

        const accounts = crowd.accounts(50)

        expect(new Set(accounts).size).toBe(50)
        expect(crowd.accounts(50)).toEqual(accounts)
        const names = accounts.map((account) => crowd.nameplateOf(account)!.name)
        expect(new Set(names).size).toBe(50)
        expect(accounts.some((account) => crowd.badgeOf(account)?.wornTitle !== undefined)).toBe(true)
        expect(accounts.filter((account) => crowd.nameplateOf(account)!.guest)
            .every((account) => crowd.badgeOf(account)?.wornTitle === undefined)).toBe(true)
        expect(crowd.nameplateOf("account-nobody")).toBeUndefined()
    })
})
