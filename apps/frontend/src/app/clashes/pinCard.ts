import type {Clash} from "../../backends/clashes.ts"
import type {PinLook} from "./clashPins.ts"

export type Box = {left: number, top: number, right: number, bottom: number}
export type Side = "above" | "below" | "right" | "left"
export type CardSpot = {side: Side, x: number, y: number}
export type PinBoxes = {head: Box, whole: Box}

const GAP_PX = 8
// The card's .panel drop shadow, --drop-l.
const DROP = {x: 5, y: 8}

export function placeCard(pin: PinBoxes, card: {width: number, height: number}, free: Box): CardSpot {
    const {head, whole} = pin
    const centreX = (head.left + head.right) / 2
    const centreY = (head.top + head.bottom) / 2
    const spots: CardSpot[] = [
        {side: "above", x: centreX - card.width / 2, y: whole.top - GAP_PX - DROP.y - card.height},
        {side: "below", x: centreX - card.width / 2, y: whole.bottom + GAP_PX},
        {side: "right", x: whole.right + GAP_PX, y: centreY - card.height / 2},
        {side: "left", x: whole.left - GAP_PX - DROP.x - card.width, y: centreY - card.height / 2},
    ]
    const placed = spots.map((spot) => ({
        side: spot.side,
        x: clamp(spot.x, free.left, free.right - card.width),
        y: clamp(spot.y, free.top, free.bottom - card.height),
        room: roomOf(spot, card, free),
    }))
    const clear = (spot: CardSpot) => !overlaps({left: spot.x, top: spot.y, right: spot.x + card.width + DROP.x, bottom: spot.y + card.height + DROP.y}, whole)
    const best = placed.find((spot) => spot.room >= 0)
        ?? placed.find(clear)
        ?? placed.reduce((a, b) => b.room > a.room ? b : a)
    return {side: best.side, x: best.x, y: best.y}
}

function roomOf(spot: CardSpot, card: {width: number, height: number}, free: Box): number {
    switch (spot.side) {
        case "above":
            return spot.y - free.top
        case "below":
            return free.bottom - spot.y - card.height
        case "right":
            return free.right - spot.x - card.width
        case "left":
            return spot.x - free.left
    }
}

function overlaps(a: Box, b: Box): boolean {
    return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom
}

function clamp(value: number, low: number, high: number): number {
    return Math.max(low, Math.min(value, Math.max(low, high)))
}

export type When =
    | {kind: "opened", at: number}
    | {kind: "started", at: number}
    | {kind: "startUnknown"}

// startsAt is startDelayMs after the lock.
export function whenOf(clash: Pick<Clash, "openedAt" | "startsAt">, look: PinLook, startDelayMs: number | undefined, now: number): When {
    if (look.kind === "waiting") return {kind: "opened", at: clash.openedAt}
    if (clash.startsAt === undefined || startDelayMs === undefined) return look.kind === "fighting" ? {kind: "startUnknown"} : {kind: "opened", at: clash.openedAt}
    const lockedAt = clash.startsAt - startDelayMs
    return {kind: "started", at: Math.min(lockedAt, now)}
}
