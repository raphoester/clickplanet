import {MissionSlate, FlagMission, FlagMissionOrder, Mission, MissionOrder, MissionRates} from "../backends/missions.ts"
import {Countdown, countdownTo} from "./seasonClock.ts"
import {keysOf, Marks} from "./guides.ts"

export function reachedOf(order: MissionOrder | FlagMissionOrder): number {
    switch (order.kind) {
        case "takeFor":
        case "takeFrom":
        case "takeIn":
        case "takeFromIn":
            return Math.min(order.taken, order.goal)
        case "bombIn":
        case "shieldTiles":
        case "catchBoxes":
        case "answerQuizzes":
        case "fortifyTiles":
        case "breakShields":
            return Math.min(order.reached, order.goal)
    }
}

const STAGES = ["new", "done", "paid"] as const

// A mission is news again each time it moves on: drawn, then done, then paid.
export type MissionStage = typeof STAGES[number]

export type SeenMissions = Readonly<Record<string, MissionStage>>

export function stageOf(mission: Mission): MissionStage {
    if (mission.paid) return "paid"
    return mission.done ? "done" : "new"
}

export function unseen(missions: readonly Mission[], seen: SeenMissions): number {
    return missions.filter((mission) => {
        const was = seen[mission.id]
        return was === undefined || STAGES.indexOf(was) < STAGES.indexOf(stageOf(mission))
    }).length
}

export function seenNow(missions: readonly Mission[]): SeenMissions {
    return Object.fromEntries(missions.map((mission) => [mission.id, stageOf(mission)]))
}

// A mission seen at a stage is marked by its id and stage: two browsers' marks read as the furthest stage either saw.
export function seenMarkOf(id: string, stage: MissionStage): string {
    return `${id}:${stage}`
}

export function seenMissionsOf(marks: Marks): SeenMissions {
    const seen: Record<string, MissionStage> = {}
    for (const key of keysOf(marks, "mission")) {
        const at = key.lastIndexOf(":")
        const id = key.slice(0, at)
        const stage = key.slice(at + 1) as MissionStage
        if (at <= 0 || !STAGES.includes(stage)) continue
        const was = seen[id]
        if (was === undefined || STAGES.indexOf(was) < STAGES.indexOf(stage)) seen[id] = stage
    }
    return seen
}

// The marks a page that shows these missions makes: each one at a stage further than seen.
export function newlySeen(missions: readonly Mission[], seen: SeenMissions): string[] {
    return Object.entries(seenNow(missions))
        .filter(([id, stage]) => seen[id] === undefined || STAGES.indexOf(seen[id]) < STAGES.indexOf(stage))
        .map(([id, stage]) => seenMarkOf(id, stage))
}

export function parseSeenMissions(raw: string | null): SeenMissions {
    if (raw === null) return {}

    let stored: unknown
    try {
        stored = JSON.parse(raw)
    } catch {
        return {}
    }
    if (typeof stored !== "object" || stored === null || Array.isArray(stored)) return {}

    return Object.fromEntries(Object.entries(stored)
        .filter((entry): entry is [string, MissionStage] => STAGES.includes(entry[1] as MissionStage)))
}

export function newlyPaid(before: readonly Mission[], after: readonly Mission[]): Mission[] {
    return after.filter((mission) => mission.paid && before.some((was) => was.id === mission.id && !was.paid))
}

// The flag's mission, when it was read not done and is done now.
export function newlyDoneFlagMission(before: MissionSlate, after: MissionSlate): FlagMission | undefined {
    const was = before.flagMission
    const now = after.flagMission
    if (!was || !now || was.id !== now.id || was.done || !now.done) return undefined
    return now
}

// The server's integer math: the goal times the kind's rate, floored. Unknown with no rate for the kind.
export function xpOf(order: MissionOrder, rates: MissionRates): number | undefined {
    const rate = rates[order.kind]
    return rate && Math.floor(order.goal * rate.xp / rate.per)
}

export function timeLeft(endsAt: number, now: number): Countdown {
    return countdownTo(Math.max(endsAt, now), now)
}
