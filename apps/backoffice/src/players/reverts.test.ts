import {describe, expect, it} from "vitest"
import {AT, FakeAdmin} from "../fakeAdmin.ts"
import {RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countWords, pending, problemOf, revertsOf} from "./reverts.ts"

const account = {accountId: "account-reported"}

describe("revertsOf", () => {
    it("lists only this player's reverts with who asked each and what each gave back", async () => {
        const admin = new FakeAdmin()
        await admin.revertPlayer({...account, dryRun: true})
        await admin.revertPlayer({...account, dryRun: false})
        await admin.revertPlayer({scope: "203.0.113.7", dryRun: true})

        const past = await revertsOf(admin, account)

        expect(past.map(each => [each.dryRun, each.state, each.by, each.askedAt])).toEqual([
            [false, RevertState.DONE, {kind: "operator", accountId: "account-operator"}, AT],
            [true, RevertState.DONE, {kind: "operator", accountId: "account-operator"}, AT],
        ])
        expect(past.map(countWords)).toEqual([
            "900 tiles touched, 120 held, 118 given back, 40 shields",
            "900 tiles touched, 120 held, 40 shields",
        ])
    })

    it.each([
        [RevertState.FAILED, /failed/],
        [RevertState.STOPPED, /stopped/],
        [RevertState.UNSPECIFIED, /unknown/],
    ] as const)("explains state %i and stops polling", async (state, message) => {
        const admin = new FakeAdmin()
        admin.revertEnd = state
        await admin.revertPlayer(account)
        const [revert] = await revertsOf(admin, account)
        expect(pending(revert)).toBe(false)
        expect(problemOf(revert)).toMatch(message)
    })

    it("distinguishes a request outside the history window from a failed job", () => {
        expect(problemOf(undefined)).toMatch(/no longer in the last 20/)
    })
})
