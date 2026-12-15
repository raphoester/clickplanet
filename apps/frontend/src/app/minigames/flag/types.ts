export type Point = {x: number, y: number}

export type FlagRules = {
    speed: number
    turnRate: number
    roundSeconds: number
    boost: number
    grace: number
    spin: number
    reach: number
}

export const FLAG_RULES: FlagRules = {
    speed: 10.5, turnRate: 5.2, roundSeconds: 120, boost: 1.5, grace: 1.5, spin: 1, reach: 1.45,
}

export const FLAG_HZ = 30
export const FLAG_DENSITY = 800

export type FlagPilot = Point & {
    heading: number
    want: number
    boosted: boolean
    spinUntil: number
    interceptions: number
    steals: number
}

export type FlagScore = {ticks: number, best: number, interceptions: number}

// Pilot and team indices start at zero. Times are in seconds, possession in 30 Hz ticks.
export type FlagState = {
    pilots: FlagPilot[]
    carrier: number
    hook: Point
    safeUntil: number
    streak: number
    scores: FlagScore[]
    halfWidth: number
    trailCount: number
}

export type FlagFrame = FlagState & {
    time: number
    // Oldest to newest. Each tick of a possession adds the current hook at the end.
    trail: Point[]
}

export type FlagSetup = {
    teams: string[]
    teamOf: number[]
    rules: FlagRules
}
