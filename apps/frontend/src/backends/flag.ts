export type Point = {x: number, y: number}

export type FlagShot = Point & {heading: number, owner: number, until: number}

export type FlagRules = {
    speed: number
    turnRate: number
    roundSeconds: number
    boost: number
    grace: number
    spin: number
    reach: number
}

export type FlagBonus = "gust" | "shield" | "fire"

export type FlagPilot = Point & {
    heading: number
    want: number
    side: number
    boosted: boolean
    spinUntil: number
    shieldUntil?: number
    fireUntil?: number
    gustUntil?: number
    pickupTick?: number
    pickupKind?: FlagBonus
    gustCharges?: number
    shieldCharges?: number
    fireCharges?: number
    interceptions: number
    steals: number
}

export type FlagScore = {ticks: number, best: number, interceptions: number}

// Pilot and team indices start at zero. Times are in seconds, possession in 30 Hz ticks.
export type FlagObjective = {
    carrier: number
    hook: Point
    safeUntil: number
    streak: number
    halfWidth: number
    trailCount: number
    gust?: Point
}

export type Ribbon = FlagObjective & {trail: Point[]}

export type FlagState = FlagObjective & {
    pilots: FlagPilot[]
    scores: FlagScore[]
    additional?: Ribbon[]
    shields?: Point[]
    volley?: Point
    shots?: FlagShot[]
}

export const FIRE_DURATION = 5
export const GUST_DURATION = 1.2

export const FLAG_RULES: FlagRules = {
    speed: 10.5, turnRate: 5.2, roundSeconds: 120, boost: 1.35, grace: 1.5, spin: 0.6, reach: 1.45,
}
