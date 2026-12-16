import type {FlagFrame, FlagObjective, Ribbon} from "./types.ts"

// Slot zero travels in the original fields. Other slots have the same
// lifetime as the round, including while unclaimed or changing hands.
export function flagsOf(frame: FlagFrame): Ribbon[] {
    return [frame, ...frame.additional ?? []]
}

export function carriedBy(frame: FlagObjective & {additional?: Ribbon[]}, pilot: number) {
    return frame.carrier === pilot ? frame : frame.additional?.find(flag => flag.carrier === pilot)
}

export function withFlag(frame: FlagFrame, flag: Ribbon): FlagFrame {
    return frame === flag ? frame : {...frame, ...flag, gust: flag.gust}
}

// The pilot always sees their own run. Otherwise guide them to an available
// ring before a friendly escort. The minimap still shows every objective.
export function focusOf(frame: FlagFrame, pilot: number, teamOf: number[]) {
    if (!frame.additional?.length) return frame
    const p = frame.pilots[pilot]
    let best = Infinity, chosen: Ribbon = frame
    for (const flag of flagsOf(frame)) {
        if (flag.carrier === pilot) return withFlag(frame, flag)
        const d = Math.hypot(flag.hook.x - p.x, flag.hook.y - p.y)
        const cost = teamOf[flag.carrier] === teamOf[pilot] ? d + 18 : d
        if (cost < best) {
            best = cost
            chosen = flag
        }
    }
    return withFlag(frame, chosen)
}
