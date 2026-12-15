import type {FlagRules, FlagState, Point} from "../../../backends/flag.ts"
export type {FlagRules, FlagState, FlagScore, FlagPilot, Point} from "../../../backends/flag.ts"

export const FLAG_RULES: FlagRules = {
    speed: 10.5, turnRate: 5.2, roundSeconds: 120, boost: 1.5, grace: 1.5, spin: 1, reach: 1.45,
}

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
