import type {FlagRules, FlagState, Point} from "../../../backends/flag.ts"
export type {FlagRules, FlagState, FlagScore, FlagPilot, FlagShot, Point} from "../../../backends/flag.ts"

export {FIRE_DURATION, FLAG_RULES} from "../../../backends/flag.ts"

export const FLAG_HZ = 30
export const FLAG_DENSITY = 800
export const RECOVERY = 1.2
export const GUST_RADIUS = 2.1
export const GUST_DURATION = 1.2
export const SHIELD_RADIUS = 2.1
export const SHIELD_DURATION = 6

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
