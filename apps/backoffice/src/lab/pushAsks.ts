import {PushAskCount, PushAskStep} from "../gen/grpc/auth/v1/admin_pb.ts"
import {Device} from "../gen/grpc/auth/v1/auth_pb.ts"

export type PushAskRow = {device: string, shown: number, yes: number, no: number}

const DEVICES: [Device, string][] = [
    [Device.ANDROID, "Android"],
    [Device.IPHONE, "iPhone"],
    [Device.DESKTOP, "Desktop"],
    [Device.OTHER, "Other"],
]

// A row per device, then all of them: the fake door's first ask alone, never the re-ask of an account that said yes.
export function pushAskRowsOf(counts: PushAskCount[]): PushAskRow[] {
    const rows = DEVICES.map(([device, name]) => {
        const of = (step: PushAskStep) => counts
            .filter(count => !count.reask && count.device === device && count.step === step)
            .reduce((sum, count) => sum + count.accounts, 0)
        return {device: name, shown: of(PushAskStep.SHOWN), yes: of(PushAskStep.YES), no: of(PushAskStep.NO)}
    })
    const all = rows.reduce((sum, row) => ({
        device: "All", shown: sum.shown + row.shown, yes: sum.yes + row.yes, no: sum.no + row.no,
    }), {device: "All", shown: 0, yes: 0, no: 0})
    return [...rows, all]
}

export function yesShareOf(row: PushAskRow): number | undefined {
    return row.shown === 0 ? undefined : row.yes / row.shown
}
