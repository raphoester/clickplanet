import {XpGain, XpSource} from "../backends/progression.ts"

// One gain on the level's line: what a source gave, with what the same source gave since it showed.
export type XpPop = {
    source: XpSource
    xp: number
    // One per pop, in the order they came.
    key: number
    // The gains added to it since it came: the line bumps at each one.
    bumps: number
}

// The pop on the line, and the ones waiting their turn, one per source.
export type XpPops = {
    shown?: XpPop
    waiting: XpPop[]
    next: number
}

export const NO_POPS: XpPops = {waiting: [], next: 1}

export const CLICK_HOLD_MS = 1800
export const HOLD_MS = 3200

export function isClickGain(source: XpSource): boolean {
    return source === "tilesTaken" || source === "voidStrikes"
}

export function holdOf(pop: XpPop): number {
    return isClickGain(pop.source) ? CLICK_HOLD_MS : HOLD_MS
}

// Clicks keep counting while rarer gains take the line, so the first take of the day shows its day before its tile.
export function poppedIn(pops: XpPops, gains: readonly XpGain[]): XpPops {
    return gains.reduce(added, pops)
}

// Keep the same priority in the queue, where a run of hits could otherwise hide another reward.
export function poppedOut(pops: XpPops): XpPops {
    const shown = pops.waiting.find((pop) => !isClickGain(pop.source)) ?? pops.waiting[0]
    return {...pops, shown, waiting: pops.waiting.filter((pop) => pop !== shown)}
}

function added(pops: XpPops, gain: XpGain): XpPops {
    if (gain.xp <= 0) return pops
    if (pops.shown?.source === gain.source) return {...pops, shown: merged(pops.shown, gain)}

    const waiting = pops.waiting.findIndex((pop) => pop.source === gain.source)
    if (waiting !== -1) {
        return {...pops, waiting: pops.waiting.map((pop, i) => i === waiting ? merged(pop, gain) : pop)}
    }

    const pop: XpPop = {source: gain.source, xp: gain.xp, key: pops.next, bumps: 0}
    const next = pops.next + 1
    if (!pops.shown) return {...pops, shown: pop, next}
    if (isClickGain(pops.shown.source) && !isClickGain(gain.source)) {
        return {shown: pop, waiting: [...pops.waiting, pops.shown], next}
    }
    return {...pops, waiting: [...pops.waiting, pop], next}
}

function merged(pop: XpPop, gain: XpGain): XpPop {
    return {...pop, xp: pop.xp + gain.xp, bumps: pop.bumps + 1}
}
