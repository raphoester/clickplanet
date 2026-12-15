export type Practice = {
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
    loopAngle: number
    loopRecharge: number
    knockout: number
}

export type PlaneMatch = {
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
    // The caller watches the match: plane names no seat of its own.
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

// watchers: how many watch the match now.
export type PlaneTick = {time: number, ack: number, planes: PlaneState[], events: PlaneEvent[], watchers: number}

export type Standing = {country: string, tiles: number, kills: number, deaths: number}

export type MatchOver = {matchId: string, standings: Standing[]}

export type MinigameEvent =
    | {kind: "practice", practice: Practice}
    | {kind: "match", match: PlaneMatch}
    | {kind: "tick", tick: PlaneTick}
    | {kind: "over", over: MatchOver}
    | {kind: "calledOff", matchId: string}

export type PlaneCommand = {seq: number, steers: number[], loop: boolean, bombs: number, view: number}

export interface MinigamesBackend {
    follow(onEvent: (event: MinigameEvent) => void): () => void

    joinPractice(country: string): Promise<void>

    leavePractice(): Promise<void>

    sendInputs(matchId: string, commands: PlaneCommand[]): Promise<void>

    // Watches a match the caller does not fly, until its end or a refusal; the stream reopens on a drop.
    watch(matchId: string, onEvent: (event: MinigameEvent) => void, onRefused: (refusal: WatchRefused) => void): () => void
}

// The server took no more of the account's plane commands this second: another tab or device flies its plane too.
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

// over: the match is not running (it ended, or a restart lost it). full: the match has as many watchers as it takes.
// busy: the server has, or the caller opened too many watches. pilot: the caller flies this match.
export class WatchRefused extends Error {
    constructor(readonly reason: "over" | "full" | "busy" | "network" | "elsewhere" | "pilot") {
        super(`the server refused the watch: ${reason}`)
        this.name = "WatchRefused"
    }
}
