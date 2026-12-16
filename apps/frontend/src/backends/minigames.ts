import type {FlagBonus, FlagRules, FlagState, Point} from "./flag.ts"

export type Game = "plane" | "loop" | "flag"

export type Practice = {
    game: Game
    open: boolean
    seated: boolean
    seats: {accountId: string, country: string}[]
    startsAt?: number
}

export type PlaneGrid = {
    centre: {x: number, y: number, z: number}
    unit: number
    cols: number
    rows: number
    x0: number
    y0: number
    cells: number[]
}

export type PlaneRules = {
    speed: number
    turnRate: number
    bombRadius: number
    bombs: number
    reload: number
    roundSeconds: number
    loopRecharge: number
    knockout: number
}

export type PlaneMatch = {
    game: "plane"
    matchId: string
    board: string
    provinceId: number
    grid: PlaneGrid
    teams: string[]
    pilots: {accountId: string, team: number}[]
    plane: number
    rules: PlaneRules
    owners: number[]
    forts: {tile: number, capital: boolean, home: number}[]
    pads: {x: number, y: number}[]
    time: number
    heard: number
    watching: boolean
}

export type PlaneState = {
    x: number
    y: number
    heading: number
    want: number
    turn: number
    clock: number
    alive: boolean
    hp: number
    bombs: number
    reload: number
    loopAt: number
    loopFrom: number
    loopTo: number
    loopReadyAt: number
    boostUntil: number
    shieldUntil: number
    respawnAt: number
    downAt: number
    comebackX: number
    comebackY: number
    kills: number
    deaths: number
    repairing: boolean
    cmd: number
    gunAt: number
    padReady: number[]
}

export type PlaneEvent =
    | {kind: "shot", plane: number, cmd: number, x: number, y: number, vx: number, vy: number, target: number, at: number}
    | {kind: "hit", plane: number, by: number, bullet: number, hp: number, at: number}
    | {kind: "kill", plane: number, by: number, at: number, comebackX: number, comebackY: number, respawnAt: number}
    | {kind: "drop", plane: number, cmd: number, x0: number, y0: number, x: number, y: number, at: number, lands: number}
    | {kind: "landing", plane: number, cmd: number, x: number, y: number, team: number, at: number, tiles: number[]}
    | {kind: "shell", x0: number, y0: number, x: number, y: number, at: number, bursts: number, team: number, target: number}

export type PlaneTick = {game: "plane", time: number, ack: number, planes: PlaneState[], events: PlaneEvent[], watchers: number}

export type Standing = {country: string, tiles: number, kills: number, deaths: number, flagTrail?: Point[]}

export type MatchOver = {matchId: string, standings: Standing[]}

export type LoopRules = {
    speed: number
    turnPerSpeed: number
    roundSeconds: number
    respawnSeconds: number
    selfGrace: number
}

export type LoopHome = {x: number, y: number, radius: number, tile: number}

export type LoopMatch = {
    game: "loop"
    matchId: string
    board: string
    provinceId: number
    grid: PlaneGrid
    teams: string[]
    pilots: {accountId: string, team: number}[]
    pilot: number
    rules: LoopRules
    owners: number[]
    homes: LoopHome[]
    trails: number[][]
    time: number
    heard: number
    watching: boolean
}

export type LoopPilotState = {
    x: number
    y: number
    heading: number
    want: number
    side: number
    alive: boolean
    respawnAt: number
    tile: number
    kills: number
    deaths: number
    cmd: number
    trail: number[]
}

export type LoopEvent =
    | {kind: "capture", pilot: number, team: number, x: number, y: number, at: number, tiles: number[], stolen: number}
    | {kind: "cut", pilot: number, by: number, x: number, y: number, at: number, respawnAt: number, lost: number[]}
    | {kind: "respawn", pilot: number, x: number, y: number, heading: number, at: number, tiles: number[]}

export type LoopTick = {game: "loop", time: number, ack: number, pilots: LoopPilotState[], events: LoopEvent[], watchers: number}

export type LoopCommand = {seq: number, want: number}

export type FlagCommand = LoopCommand & {activate?: FlagBonus}

export type FlagMatch = Pick<LoopMatch, "matchId" | "board" | "provinceId" | "grid" | "teams" | "pilots" | "pilot" | "time" | "heard" | "watching"> & {
    game: "flag"
    rules: FlagRules
    state: FlagState
    trail: Point[]
}

export type FlagTick = {game: "flag", time: number, ack: number, state: FlagState, watchers: number}

export type Match = PlaneMatch | LoopMatch | FlagMatch
export type Tick = PlaneTick | LoopTick | FlagTick

export type MinigameEvent =
    | {kind: "noMatch"}
    | {kind: "practice", practice: Practice}
    | {kind: "match", match: Match}
    | {kind: "tick", tick: Tick}
    | {kind: "over", over: MatchOver}
    | {kind: "calledOff", matchId: string}

export type PlaneCommand = {seq: number, steers: number[], loop: boolean, bombs: number, view: number}

export type MatchStats = {
    matchId: string
    rttP50Ms: number
    rttP95Ms: number
    tickGapP50Ms: number
    tickGapP95Ms: number
    tickGapMaxMs: number
    tickGapsOver100Ms: number
    tickGapsOver250Ms: number
    corrections: number
    knocks: number
    correctionP50Tiles: number
    correctionP95Tiles: number
    correctionMaxTiles: number
    extrapolatedShare: number
    frozenShare: number
    fpsP50: number
    fpsP5: number
    framesOver50Ms: number
    playedSeconds: number
    hiddenSeconds: number
    touch: boolean
}

export interface MinigamesBackend {
    follow(onEvent: (event: MinigameEvent) => void): () => void

    joinPractice(country: string, game: Game): Promise<void>

    leavePractice(game: Game): Promise<void>

    sendInputs(matchId: string, commands: PlaneCommand[]): Promise<void>

    sendLoopInputs(matchId: string, commands: LoopCommand[]): Promise<void>

    sendFlagInputs(matchId: string, commands: FlagCommand[]): Promise<void>

    reportMatchStats(stats: MatchStats): Promise<void>

    watch(matchId: string, onEvent: (event: MinigameEvent) => void, onRefused: (refusal: WatchRefused) => void): () => void
}

export class InputsRefused extends Error {
    constructor() {
        super("the server refused the plane's commands: too many this second")
        this.name = "InputsRefused"
    }
}

export class PracticeRefused extends Error {
    constructor(readonly reason: "closed" | "inMatch" | "full" | "countryTaken" | "signedOut") {
        super(`the practice room refused: ${reason}`)
        this.name = "PracticeRefused"
    }
}

export class WatchRefused extends Error {
    constructor(readonly reason: "over" | "full" | "busy" | "network" | "elsewhere" | "pilot") {
        super(`the server refused the watch: ${reason}`)
        this.name = "WatchRefused"
    }
}
