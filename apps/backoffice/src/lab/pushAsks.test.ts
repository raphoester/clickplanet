import {describe, expect, it} from "vitest"
import {PushAskCount, PushAskStep} from "../gen/grpc/auth/v1/admin_pb.ts"
import {Device} from "../gen/grpc/auth/v1/auth_pb.ts"
import {grantedShareOf, PUSH_START, pushAskRowsOf, pushAskWindowsOf, yesShareOf} from "./pushAsks.ts"

describe("pushAskRowsOf", () => {
    it("counts each step by device, then all of them", () => {
        const rows = pushAskRowsOf([
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 10}),
            new PushAskCount({step: PushAskStep.YES, device: Device.ANDROID, accounts: 4}),
            new PushAskCount({step: PushAskStep.GRANTED, device: Device.ANDROID, accounts: 3}),
            new PushAskCount({step: PushAskStep.DENIED, device: Device.ANDROID, accounts: 1}),
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.DESKTOP, accounts: 5}),
            new PushAskCount({step: PushAskStep.NO, device: Device.DESKTOP, accounts: 4}),
        ], false)

        expect(rows).toEqual([
            {device: "Android", shown: 10, yes: 4, no: 0, granted: 3, denied: 1},
            {device: "iPhone", shown: 0, yes: 0, no: 0, granted: 0, denied: 0},
            {device: "Desktop", shown: 5, yes: 0, no: 4, granted: 0, denied: 0},
            {device: "Other", shown: 0, yes: 0, no: 0, granted: 0, denied: 0},
            {device: "All", shown: 15, yes: 4, no: 4, granted: 3, denied: 1},
        ])
        expect(yesShareOf(rows[0])).toBe(0.4)
        expect(grantedShareOf(rows[0])).toBe(0.75)
        expect(grantedShareOf(rows[2])).toBeUndefined()
    })

    it("keeps the first ask and the re-ask apart", () => {
        const counts = [
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 10}),
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 4, reask: true}),
            new PushAskCount({step: PushAskStep.YES, device: Device.ANDROID, accounts: 3, reask: true}),
            new PushAskCount({step: PushAskStep.GRANTED, device: Device.ANDROID, accounts: 2, reask: true}),
        ]

        expect(pushAskRowsOf(counts, false)[0]).toEqual({device: "Android", shown: 10, yes: 0, no: 0, granted: 0, denied: 0})
        expect(pushAskRowsOf(counts, true)[0]).toEqual({device: "Android", shown: 4, yes: 3, no: 0, granted: 2, denied: 0})
    })

    it("has no share with nothing to divide by", () => {
        const [, iphone] = pushAskRowsOf([], false)
        expect(yesShareOf(iphone)).toBeUndefined()
        expect(grantedShareOf(iphone)).toBeUndefined()
    })
})

describe("pushAskWindowsOf", () => {
    it("reads the fake door apart, up to the prompt's first day", () => {
        const since = new Date("2026-11-25T00:00:00Z")
        expect(pushAskWindowsOf(since)).toEqual({fakeDoor: {since, until: PUSH_START}, prompt: {since: PUSH_START}})
    })

    it("reads one window from the prompt's first day on", () => {
        expect(pushAskWindowsOf(PUSH_START)).toEqual({prompt: {since: PUSH_START}})
        const since = new Date("2026-12-12T00:00:00Z")
        expect(pushAskWindowsOf(since)).toEqual({prompt: {since}})
    })
})
