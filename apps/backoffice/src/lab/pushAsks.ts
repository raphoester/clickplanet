import {PushAskCount, PushAskStep} from "../gen/grpc/auth/v1/admin_pb.ts"
import {Device} from "../gen/grpc/auth/v1/auth_pb.ts"

export type PushAskRow = {device: string, shown: number, yes: number, no: number, granted: number, denied: number}

// The first day the card's yes opened the browser's prompt; before it, the fake door asked shown, yes and no alone.
export const PUSH_START = new Date("2026-12-09T00:00:00Z")

const DEVICES: [Device, string][] = [
    [Device.ANDROID, "Android"],
    [Device.IPHONE, "iPhone"],
    [Device.DESKTOP, "Desktop"],
    [Device.OTHER, "Other"],
]

// A row per device, then all of them: the first ask's steps, or the re-ask's.
export function pushAskRowsOf(counts: PushAskCount[], reask: boolean): PushAskRow[] {
    const rows = DEVICES.map(([device, name]) => {
        const of = (step: PushAskStep) => counts
            .filter(count => count.reask === reask && count.device === device && count.step === step)
            .reduce((sum, count) => sum + count.accounts, 0)
        return {
            device: name, shown: of(PushAskStep.SHOWN), yes: of(PushAskStep.YES), no: of(PushAskStep.NO),
            granted: of(PushAskStep.GRANTED), denied: of(PushAskStep.DENIED),
        }
    })
    const all = rows.reduce((sum, row) => ({
        device: "All", shown: sum.shown + row.shown, yes: sum.yes + row.yes, no: sum.no + row.no,
        granted: sum.granted + row.granted, denied: sum.denied + row.denied,
    }), {device: "All", shown: 0, yes: 0, no: 0, granted: 0, denied: 0})
    return [...rows, all]
}

export function yesShareOf(row: PushAskRow): number | undefined {
    return row.shown === 0 ? undefined : row.yes / row.shown
}

export function grantedShareOf(row: PushAskRow): number | undefined {
    return row.yes === 0 ? undefined : row.granted / row.yes
}

export type PushAskWindows = {fakeDoor?: {since: Date, until: Date}, prompt: {since: Date}}

// A day picked before the prompt reads the fake door up to it apart, so its yes never weighs on granted / yes.
export function pushAskWindowsOf(since: Date): PushAskWindows {
    if (since.getTime() >= PUSH_START.getTime()) return {prompt: {since}}
    return {fakeDoor: {since, until: PUSH_START}, prompt: {since: PUSH_START}}
}
