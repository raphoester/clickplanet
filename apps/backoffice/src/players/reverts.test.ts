import {afterEach, describe, expect, it, vi} from "vitest"
import {AT, FakeAdmin} from "../fakeAdmin.ts"
import {RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countWords, REVERT_READ_MS, revert, revertRefusal, revertsOf} from "./reverts.ts"

const account = {accountId: "account-reported"}
const scope = {scope: "203.0.113.7"}

afterEach(() => {
    vi.useRealTimers()
})

describe("revert", () => {
    it("asks, then reads the revert until it ends, and counts on a dry run and restores on the real one", async () => {
        const admin = new FakeAdmin()
        const states: RevertState[] = []

        expect(await revert(admin, account, true, state => states.push(state)))
            .toEqual({touched: 900, held: 120, restored: 0, shields: 40})
        expect(await revert(admin, account, false, () => {}))
            .toEqual({touched: 900, held: 120, restored: 118, shields: 40})
        expect(admin.askedFor("revertPlayer")).toEqual([
            {accountId: "account-reported", dryRun: true},
            {accountId: "account-reported", dryRun: false},
        ])
        expect(admin.askedFor("getReverts")).toEqual([account, account])
        expect(states).toEqual([RevertState.DONE])
    })

    it("reads again while the revert waits its turn and runs", async () => {
        vi.useFakeTimers({toFake: ["setTimeout"]})
        const admin = new FakeAdmin()
        admin.revertEnd = RevertState.WAITING
        const states: RevertState[] = []

        const counted = revert(admin, scope, true, state => states.push(state))
        await vi.advanceTimersByTimeAsync(0)
        admin.reverts[0].state = RevertState.RUNNING
        await vi.advanceTimersByTimeAsync(REVERT_READ_MS)
        admin.reverts[0].state = RevertState.DONE
        await vi.advanceTimersByTimeAsync(REVERT_READ_MS)

        expect(await counted).toEqual({touched: 900, held: 120, restored: 0, shields: 40})
        expect(states).toEqual([RevertState.WAITING, RevertState.RUNNING, RevertState.DONE])
        expect(admin.askedFor("getReverts")).toHaveLength(3)
    })

    it("says in plain words a revert that failed or that a server stop ended", async () => {
        for (const [end, words] of [
            [RevertState.FAILED, "The revert failed, and forgot no take: the server's log says why. Run it again."],
            [RevertState.STOPPED, "The server stopped while the revert ran, and it forgot no take. Run it again."],
        ] as const) {
            const admin = new FakeAdmin()
            admin.revertEnd = end

            const err = await revert(admin, account, false, () => {}).catch((e: unknown) => e)

            expect(revertRefusal(err)).toBe(words)
        }
    })

    it("stops reading once the panel is closed", async () => {
        vi.useFakeTimers({toFake: ["setTimeout"]})
        const admin = new FakeAdmin()
        admin.revertEnd = RevertState.WAITING
        const closed = new AbortController()

        const counted = revert(admin, account, true, () => {}, closed.signal).catch((e: unknown) => e)
        await vi.advanceTimersByTimeAsync(0)
        closed.abort()
        await vi.advanceTimersByTimeAsync(REVERT_READ_MS)

        expect(await counted).toBeInstanceOf(Error)
        expect(admin.askedFor("getReverts")).toHaveLength(1)
    })
})

describe("revertsOf", () => {
    it("lists the player's reverts with who asked each and what each gave back", async () => {
        const admin = new FakeAdmin()
        await revert(admin, account, true, () => {})
        await revert(admin, account, false, () => {})
        await revert(admin, scope, true, () => {})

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
})
