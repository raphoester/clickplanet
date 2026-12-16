import type {Level} from "../loop/tuning.ts"
import type {FlagRules, FlagState, Point} from "../../../backends/flag.ts"
export type {FlagBonus, FlagObjective, Ribbon, FlagRules, FlagState, FlagScore, FlagPilot, FlagShot, Point} from "../../../backends/flag.ts"

export {FIRE_DURATION, GUST_DURATION, FLAG_RULES} from "../../../backends/flag.ts"

export const BONUS_CAPACITY = {gust: 2, shield: 5, fire: 3} as const
export const FLAG_HZ = 30
export const FLAG_DENSITY = 800
export const RECOVERY = 1.2
export const GUST_RADIUS = 2.1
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
    // The server sets the exact count on join. Practice derives it from the selected ratio.
    objectives?: number
    playersPerFlag?: number
    level?: Level
}

export const PLAYERS_PER_FLAG = 8

export function flagCount(pilots: number, playersPerFlag = PLAYERS_PER_FLAG) {
    return Math.max(1, Math.ceil(pilots / playersPerFlag))
}

export function objectiveCount(setup: FlagSetup) {
    return setup.objectives ?? flagCount(setup.teamOf.length, setup.playersPerFlag)
}
