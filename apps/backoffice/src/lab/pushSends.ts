import {PushSendCount} from "../gen/grpc/alerts/v1/admin_pb.ts"
import {PushDevice} from "../gen/grpc/alerts/v1/alerts_pb.ts"

export type PushSendRow = {device: string, sent: number, opened: number}

const DEVICES: [PushDevice, string][] = [
    [PushDevice.ANDROID, "Android"],
    [PushDevice.IPHONE, "iPhone"],
    [PushDevice.DESKTOP, "Desktop"],
    [PushDevice.OTHER, "Other"],
]

// A row per device, then all of them.
export function pushSendRowsOf(counts: PushSendCount[]): PushSendRow[] {
    const rows = DEVICES.map(([device, name]) => {
        const theirs = counts.filter(count => count.device === device)
        return {
            device: name,
            sent: theirs.reduce((sum, count) => sum + count.sent, 0),
            opened: theirs.reduce((sum, count) => sum + count.opened, 0),
        }
    })
    const all = rows.reduce((sum, row) => ({device: "All", sent: sum.sent + row.sent, opened: sum.opened + row.opened}),
        {device: "All", sent: 0, opened: 0})
    return [...rows, all]
}

export function openedShareOf(row: PushSendRow): number | undefined {
    return row.sent === 0 ? undefined : row.opened / row.sent
}
