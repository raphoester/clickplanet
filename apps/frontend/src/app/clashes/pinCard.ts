import type {Clash} from "../../backends/clashes.ts"
import type {PinLook} from "./clashPins.ts"

export type Box = {left: number, top: number, right: number, bottom: number}
export type Side = "above" | "below" | "right" | "left"
export type CardSpot = {side: Side, x: number, y: number}

const GAP_PX = 8

// The card opens above its pin, else below, else beside it, always whole inside the map's free area. When no side has
// room for all of it, it takes the side with the most room and is pushed in from the edges.
export function placeCard(pin: Box, card: {width: number, height: number}, free: Box): CardSpot {
    const centreX = (pin.left + pin.right) / 2
    const centreY = (pin.top + pin.bottom) / 2
    const spots: (CardSpot & {room: number})[] = [
        {side: "above", x: centreX - card.width / 2, y: pin.top - GAP_PX - card.height, room: pin.top - GAP_PX - free.top - card.height},
        {side: "below", x: centreX - card.width / 2, y: pin.bottom + GAP_PX, room: free.bottom - pin.bottom - GAP_PX - card.height},
        {side: "right", x: pin.right + GAP_PX, y: centreY - card.height / 2, room: free.right - pin.right - GAP_PX - card.width},
        {side: "left", x: pin.left - GAP_PX - card.width, y: centreY - card.height / 2, room: pin.left - GAP_PX - free.left - card.width},
    ]
    const best = spots.find((spot) => spot.room >= 0) ?? spots.reduce((a, b) => b.room > a.room ? b : a)
    return {
        side: best.side,
        x: clamp(best.x, free.left, free.right - card.width),
        y: clamp(best.y, free.top, free.bottom - card.height),
    }
}

function clamp(value: number, low: number, high: number): number {
    return Math.max(low, Math.min(value, Math.max(low, high)))
}

export type When =
    | {kind: "opened", at: number}
    | {kind: "started", at: number}
    | {kind: "startUnknown"}

// A fight is counted from its lock: the lock tells when the match starts, startDelayMs after it.
export function whenOf(clash: Pick<Clash, "openedAt" | "startsAt">, look: PinLook, startDelayMs: number | undefined, now: number): When {
    if (look.kind === "waiting") return {kind: "opened", at: clash.openedAt}
    if (clash.startsAt === undefined || startDelayMs === undefined) return look.kind === "fighting" ? {kind: "startUnknown"} : {kind: "opened", at: clash.openedAt}
    const lockedAt = clash.startsAt - startDelayMs
    return {kind: "started", at: Math.min(lockedAt, now)}
}
