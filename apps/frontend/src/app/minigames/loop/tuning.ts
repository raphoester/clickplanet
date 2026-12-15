export type Level = "easy" | "normal" | "hard"

export const LEVELS: readonly Level[] = ["easy", "normal", "hard"]

export type CutCost = "land" | "trail"

export type Knobs = {
    level: Level
    cutCost: CutCost
    speed: number
    rivals: number
    greed: number
    hunter: number
    roundSeconds: number
    tilt: number
    zoom: number
    tilesPerPlayer: number
    zoomCap: number
    identity: boolean
    flatCamera: boolean
    planeHeight: number
    flag: string
    province: number
}

export const DEFAULT_KNOBS: Knobs = {
    level: "normal",
    cutCost: "land",
    speed: 10.5,
    rivals: 3,
    greed: 0.5,
    hunter: 1,
    roundSeconds: 120,
    tilt: 50,
    zoom: 18,
    tilesPerPlayer: 1600,
    zoomCap: 2.5,
    identity: true,
    flatCamera: false,
    planeHeight: 1,
    flag: "fr",
    province: 1,
}

const KEY = "battle-lab-loop:knobs-5"
const ROUND_5_SPEED = 9
const SPEED_KEY = "battle-lab-loop:speed-5.1"
const ROUND_KEY = "battle-lab-loop:round"

export function loadKnobs(): Knobs {
    try {
        const saved = JSON.parse(localStorage.getItem(KEY) ?? "{}")
        if (localStorage.getItem(SPEED_KEY) === null) {
            if (saved.speed === ROUND_5_SPEED) delete saved.speed
            localStorage.setItem(SPEED_KEY, "1")
        }
        return {...DEFAULT_KNOBS, ...saved}
    } catch {
        return {...DEFAULT_KNOBS}
    }
}

export function saveKnobs(knobs: Knobs) {
    try {
        localStorage.setItem(KEY, JSON.stringify(knobs))
    } catch {
        return
    }
}

export function roundSoFar(): number {
    try {
        return Number(localStorage.getItem(ROUND_KEY) ?? "0") || 0
    } catch {
        return 0
    }
}

export function nextRound(): number {
    const round = roundSoFar() + 1
    try {
        localStorage.setItem(ROUND_KEY, String(round))
    } catch {
        return round
    }
    return round
}
