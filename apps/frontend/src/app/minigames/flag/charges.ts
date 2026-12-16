import {
    BONUS_CAPACITY, FIRE_DURATION, GUST_DURATION, SHIELD_DURATION,
    type FlagBonus, type FlagPilot,
} from "./types.ts"

const duration = {gust: GUST_DURATION, shield: SHIELD_DURATION, fire: FIRE_DURATION}

export function hasRoom(p: FlagPilot, kind: FlagBonus) {
    return (p[`${kind}Charges`] ?? 0) < BONUS_CAPACITY[kind]
}

export function canActivate(p: FlagPilot, kind: FlagBonus, time: number) {
    return time >= 0 && p.spinUntil <= time + 1e-9 &&
        (p[`${kind}Charges`] ?? 0) > 0 && (p[`${kind}Until`] ?? 0) <= time + 1e-9
}

export function spend(p: FlagPilot, kind: FlagBonus, time: number) {
    if (!canActivate(p, kind, time)) return
    const key = `${kind}Charges` as const
    p[key] = p[key]! - 1
    p[`${kind}Until`] = time + duration[kind]
}
