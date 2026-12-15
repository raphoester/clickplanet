import type {FlagRules, FlagState, Point} from "../../../backends/flag.ts"
export type {FlagRules, FlagState, FlagScore, FlagPilot, Point} from "../../../backends/flag.ts"

export {FLAG_RULES} from "../../../backends/flag.ts"

export const FLAG_HZ = 30
export const FLAG_DENSITY = 800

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
