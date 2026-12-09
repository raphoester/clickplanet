import {describe, expect, it} from "vitest"
import {PushSendCount} from "../gen/grpc/alerts/v1/admin_pb.ts"
import {PushDevice} from "../gen/grpc/alerts/v1/alerts_pb.ts"
import {openedShareOf, pushSendRowsOf} from "./pushSends.ts"

describe("pushSendRowsOf", () => {
    it("counts the alerts sent and opened by device, then all of them", () => {
        const rows = pushSendRowsOf([
            new PushSendCount({device: PushDevice.ANDROID, sent: 20, opened: 5}),
            new PushSendCount({device: PushDevice.DESKTOP, sent: 4, opened: 0}),
        ])

        expect(rows).toEqual([
            {device: "Android", sent: 20, opened: 5},
            {device: "iPhone", sent: 0, opened: 0},
            {device: "Desktop", sent: 4, opened: 0},
            {device: "Other", sent: 0, opened: 0},
            {device: "All", sent: 24, opened: 5},
        ])
        expect(openedShareOf(rows[0])).toBe(0.25)
        expect(openedShareOf(rows[2])).toBe(0)
        expect(openedShareOf(rows[1])).toBeUndefined()
    })

    it("leaves out a device the page does not know", () => {
        const rows = pushSendRowsOf([new PushSendCount({device: PushDevice.UNSPECIFIED, sent: 3, opened: 1})])
        expect(rows.at(-1)).toEqual({device: "All", sent: 0, opened: 0})
    })
})
