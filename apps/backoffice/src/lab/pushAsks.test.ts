import {describe, expect, it} from "vitest"
import {PushAskCount, PushAskStep} from "../gen/grpc/auth/v1/admin_pb.ts"
import {Device} from "../gen/grpc/auth/v1/auth_pb.ts"
import {pushAskRowsOf, yesShareOf} from "./pushAsks.ts"

describe("pushAskRowsOf", () => {
    it("counts each step by device, then all of them", () => {
        const rows = pushAskRowsOf([
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 10}),
            new PushAskCount({step: PushAskStep.YES, device: Device.ANDROID, accounts: 3}),
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.DESKTOP, accounts: 5}),
            new PushAskCount({step: PushAskStep.NO, device: Device.DESKTOP, accounts: 4}),
        ])

        expect(rows).toEqual([
            {device: "Android", shown: 10, yes: 3, no: 0},
            {device: "iPhone", shown: 0, yes: 0, no: 0},
            {device: "Desktop", shown: 5, yes: 0, no: 4},
            {device: "Other", shown: 0, yes: 0, no: 0},
            {device: "All", shown: 15, yes: 3, no: 4},
        ])
        expect(yesShareOf(rows[0])).toBe(0.3)
    })

    it("leaves the re-ask out of the fake door's numbers", () => {
        const rows = pushAskRowsOf([
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 10}),
            new PushAskCount({step: PushAskStep.SHOWN, device: Device.ANDROID, accounts: 4, reask: true}),
            new PushAskCount({step: PushAskStep.YES, device: Device.ANDROID, accounts: 3, reask: true}),
        ])

        expect(rows[0]).toEqual({device: "Android", shown: 10, yes: 0, no: 0})
        expect(yesShareOf(rows[1])).toBeUndefined()
    })
})
