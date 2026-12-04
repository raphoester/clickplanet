import {between, blend, clamp, Shot} from "./clip/camera.ts"

// The camera's way in from space, on every load of the play page.
export const OPENING_SECONDS = 1.25

// The screen's zones come in once the camera is down: openingHud.css slides them for as long.
export const HUD_IN_MS = 250

// Far out, the globe is this share of its size where the camera lands.
const FAR = 0.1

// The camera comes in from this far west of where it lands, as the earth turns under it.
const SWING_RADIANS = 1.1

// arrived: the camera came down on its own. skipped: an input cut it short, and the screen shows at once.
export type Landing = "arrived" | "skipped"

// The camera this tick. arrived: the tick it comes down on its own, which the flag's landing sound marks.
export type Leg = {shot: Shot, arrived: boolean}

type Phase =
    | {kind: "waiting"}
    | {kind: "flying", from: Shot, to: Shot, since: number | undefined}
    | {kind: "jumping", to: Shot}
    | {kind: "grabbed"}
    | {kind: "down"}

export function farShotOf({direction: {x, y, z}, zoom}: Shot): Shot {
    const cos = Math.cos(-SWING_RADIANS)
    const sin = Math.sin(-SWING_RADIANS)
    return {direction: {x: x * cos + z * sin, y, z: -x * sin + z * cos}, zoom: zoom * FAR}
}

// Eased at both ends, and the zoom by ratio: the globe grows at one pace from a dot to the screen.
export function openingShotAt(from: Shot, to: Shot, share: number): Shot {
    const t = easeInOut(clamp(share))
    return {direction: blend(from.direction, to.direction, t), zoom: between(from.zoom, to.zoom, t)}
}

function easeInOut(t: number): number {
    return t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2
}

// The opening of a page: the camera from far out down to its first shot, then the screen around the globe. Any input
// cuts it short: an input on the globe leaves the camera where it was grabbed, any other sets it down where it was going.
export class Opening {
    private phase: Phase
    private readonly landings = new Set<(landing: Landing) => void>()
    private afterwards: (() => void)[] = []

    // clock: seconds. still: the player asks for reduced motion, and nothing plays.
    constructor(private readonly clock: () => number, still: boolean) {
        this.phase = still ? {kind: "down"} : {kind: "waiting"}
    }

    // The screen around the globe shows: the camera is down, or an input cut the opening short.
    get landed(): boolean {
        return this.phase.kind !== "waiting" && this.phase.kind !== "flying"
    }

    // The opening still moves the camera.
    get flying(): boolean {
        return this.phase.kind === "flying" || this.phase.kind === "jumping"
    }

    // A globe's first shot: far out on its way down to `to`, or `to` itself once the opening is over.
    begin(to: Shot): Shot {
        if (this.phase.kind !== "waiting" && this.phase.kind !== "flying") {
            this.phase = {kind: "down"}
            return to
        }
        const from = farShotOf(to)
        this.phase = {kind: "flying", from, to, since: undefined}
        return from
    }

    // The camera this tick, or undefined once the opening no longer moves it. The clock starts at the first tick, so a
    // first frame slow to draw does not eat the flight.
    next(): Leg | undefined {
        const {phase} = this
        switch (phase.kind) {
            case "flying": {
                const now = this.clock()
                phase.since ??= now
                const share = (now - phase.since) / OPENING_SECONDS
                if (share < 1) return {shot: openingShotAt(phase.from, phase.to, share), arrived: false}
                this.phase = {kind: "down"}
                this.land("arrived")
                return {shot: phase.to, arrived: true}
            }
            case "jumping":
                this.phase = {kind: "down"}
                return {shot: phase.to, arrived: false}
            case "down":
                this.runAfterwards()
                return undefined
            case "waiting":
            case "grabbed":
                return undefined
        }
    }

    // An input anywhere but on the globe: the camera is set down where it was going on the next tick, the screen shows now.
    skip() {
        const {phase} = this
        if (phase.kind === "flying") this.phase = {kind: "jumping", to: phase.to}
        else if (phase.kind === "waiting") this.phase = {kind: "down"}
        else return
        this.land("skipped")
    }

    // The player took the globe: the camera stays where it is, and what waited for the opening's end is dropped.
    grab() {
        const was = this.phase.kind
        if (was !== "flying" && was !== "jumping" && was !== "waiting") return
        this.phase = {kind: "grabbed"}
        this.afterwards = []
        if (was !== "jumping") this.land("skipped")
    }

    // Runs once the camera is down: at once if it is, on the tick after it comes down otherwise, and never once the
    // player took the globe.
    whenDown(action: () => void) {
        if (this.phase.kind === "grabbed") return
        if (this.phase.kind === "down") {
            action()
            return
        }
        this.afterwards.push(action)
    }

    onLand(listener: (landing: Landing) => void): () => void {
        this.landings.add(listener)
        return () => this.landings.delete(listener)
    }

    private land(landing: Landing) {
        for (const listener of this.landings) listener(landing)
    }

    private runAfterwards() {
        const actions = this.afterwards
        this.afterwards = []
        for (const action of actions) action()
    }
}
