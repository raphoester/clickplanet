export type TileOrder = {
    kind: "takeFor" | "takeFrom" | "takeIn"
    country: string
    goal: number
    taken: number
}

export type RaidOrder = {
    kind: "takeFromIn"
    country: string
    ground: string
    goal: number
    taken: number
}

export type BombOrder = {
    kind: "bombIn"
    country: string
    goal: number
    reached: number
}

export type ShieldOrder = {
    kind: "shieldTiles"
    shields: number
    goal: number
    reached: number
}

export type CountOrder = {
    kind: "catchBoxes" | "answerQuizzes" | "fortifyTiles"
    goal: number
    reached: number
}

// One shape per kind of mission; a kind the client does not know is not read.
export type MissionOrder = TileOrder | RaidOrder | BombOrder | ShieldOrder | CountOrder

export type BreakOrder = {
    kind: "breakShields"
    country: string
    goal: number
    reached: number
}

export type FlagMissionOrder = TileOrder | BreakOrder

// A mission pays XP: its goal times its kind's rate, which progression keeps (MissionRates).
export type Mission = {
    id: string
    order: MissionOrder
    done: boolean
    paid: boolean
}

// The flag's own: every player of it counts on it, and it gives the flag season points.
export type FlagMission = {
    id: string
    order: FlagMissionOrder
    points: number
    done: boolean
}

// The player's missions, one after another: the ones it finished in the last 24 hours, then the ones open. Paused
// while the rules in force play none, as a battle may; nextAt is when the next comes once it finished its most.
export type MissionSlate = {
    missions: Mission[]
    paused: boolean
    nextAt?: number
    flagMission?: FlagMission
}

export interface MissionsBackend {
    missions(): Promise<MissionSlate>

    // The missions at once, then again after each fact of the caller, once a second at most.
    follow(onDay: (day: MissionSlate) => void): () => void
}

// XP for every `per` of a mission's goal, floored, as the server counts it.
export type MissionRate = {
    xp: number
    per: number
}

export type MissionRates = Readonly<Partial<Record<MissionOrder["kind"], MissionRate>>>
