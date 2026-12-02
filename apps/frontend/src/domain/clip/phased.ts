import {between, blend, clamp, framingOf, Shot, smooth} from "./camera.ts"
import {angleBetween, dot, meanOf, Point} from "./geometry.ts"
import {Phase, Thrust} from "./phases.ts"
import {Said, VOICE_AT_SECONDS} from "./voice.ts"

// When a phase is said: seconds into the clip, from its first line's first word to its last line's last.
export type Spoken = {phase: number, from: number, to: number}

// Where the clip is in its phases: the phase, and how far into what is said of it, from 0 to 1.
export type InPhase = {phase: number, share: number}

// The flight from one phase's place to the next: it starts on the breath between them and lands into the next line.
const FLIGHT_SECONDS = 0.8

// Over a phase the camera closes in this much, so it never sits still.
const PUSH = 1.15

// The framing of a phase is a little wider than its fighting, so the arrows' tails show too.
const PHASE_CONTEXT = 0.85

const ARROW_FADES_SECONDS = 0.3

// How high an arrow arcs over the ground, at its middle, as a share of the globe's radius per radian it spans.
const ARROW_LIFT = 0.12

const ARROW_STEPS = 24

// An arrow is at least this share of the screen's width, its tail drawn back: a short push still shows its way.
const SHORTEST_ARROW = 0.12

// The pull back out to the whole front, after the last word.
const PULL_BACK_SECONDS = 1.2

// lines: the voice's, as voice.mjs timed them. phaseOfLine: the phase each line tells, from 0, in order.
export function spokenOf(lines: readonly Said[], phaseOfLine: readonly number[], phases: number): Spoken[] {
    if (phaseOfLine.length !== lines.length) {
        throw new Error(`each of the voice's ${lines.length} lines tells a phase: ${phaseOfLine.length} given`)
    }
    const spoken: Spoken[] = []
    lines.forEach(({from, to}, i) => {
        const phase = phaseOfLine[i]
        if (!Number.isInteger(phase) || phase < 0 || phase >= phases) throw new Error(`line ${i + 1} tells phase ${phase + 1}, of ${phases}`)
        const last = spoken.at(-1)
        if (last !== undefined && phase < last.phase) throw new Error(`line ${i + 1} goes back to phase ${phase + 1}: the phases are told in order`)
        if (last?.phase === phase) last.to = VOICE_AT_SECONDS + to
        else spoken.push({phase, from: VOICE_AT_SECONDS + from, to: VOICE_AT_SECONDS + to})
    })
    return spoken
}

// Before its first word a phase waits at its start, and after its last it holds its end until the next is said.
export function inPhaseAt(spoken: readonly Spoken[], seconds: number): InPhase {
    let current = spoken[0]
    for (const one of spoken) if (seconds >= one.from) current = one
    return {phase: current.phase, share: clamp((seconds - current.from) / Math.max(1e-3, current.to - current.from))}
}

// Each phase framed on its fighting and its arrow, closing in while it is said; a flight between two; the whole front
// after the last word. overview: the whole front's framing.
export function phasedCameraOf(
    phases: readonly Phase[],
    spoken: readonly Spoken[],
    points: (phase: Phase) => readonly Point[],
    overview: Shot,
    close: number,
    aspect: number,
): (seconds: number) => Shot {
    const framed = phases.map((phase) => {
        const {direction, zoom} = framingOf([...points(phase), ...phase.thrusts.flatMap(({keys}) => keys.map(({point}) => point))], aspect)
        return {direction, zoom: Math.max(overview.zoom, Math.min(close, zoom * PHASE_CONTEXT))}
    })
    const shotIn = (k: number, seconds: number): Shot => {
        const {phase, from, to} = spoken[k]
        const {direction, zoom} = framed[phase]
        return {direction, zoom: zoom * PUSH ** smooth(clamp((seconds - from) / Math.max(1e-3, to - from)))}
    }
    const end = spoken.at(-1)!.to
    return (seconds) => {
        let k = 0
        while (k + 1 < spoken.length && seconds >= spoken[k + 1].from - FLIGHT_SECONDS / 2) k++
        let shot = shotIn(k, seconds)
        if (k > 0) {
            const start = spoken[k].from - FLIGHT_SECONDS / 2
            const t = smooth(clamp((seconds - start) / FLIGHT_SECONDS))
            if (t < 1) {
                const left = shotIn(k - 1, start)
                shot = {direction: blend(left.direction, shot.direction, t), zoom: between(left.zoom, shot.zoom, t)}
            }
        }
        const out = smooth(clamp((seconds - end) / PULL_BACK_SECONDS))
        return out > 0 ? {direction: blend(shot.direction, overview.direction, out), zoom: between(shot.zoom, overview.zoom, out)} : shot
    }
}

// An arrow as it is drawn on a frame: its path on the screen, from 0 to 1 across and down, and how opaque.
export type DrawnArrow = {path: {x: number, y: number}[], opacity: number}

// The arrows of the phase being said: each push's, its tip on the push's latest takes as the replay reaches them, so it
// grows with the front; they hold on the breath and fade before the next phase.
export function arrowsAt(
    phases: readonly Phase[], spoken: readonly Spoken[], seconds: number, replayAt: number, shot: Shot, aspect: number,
): DrawnArrow[] {
    const k = spoken.findIndex(({from, to}) => seconds >= from - FLIGHT_SECONDS / 2 && seconds < to + ARROW_FADES_SECONDS)
    if (k === -1) return []
    const {phase, from, to} = spoken[k]
    const opacity = clamp((to + ARROW_FADES_SECONDS - seconds) / ARROW_FADES_SECONDS) * clamp((seconds - from + FLIGHT_SECONDS / 2) / 0.2)
    if (opacity <= 0) return []
    const shortest = SHORTEST_ARROW * 2 * aspect / shot.zoom
    return phases[phase].thrusts.flatMap((thrust) => {
        const path = groundOf(thrust, shortest)
        const reached = reachedOf(thrust, replayAt)
        if (reached <= 0) return []
        const steps = Math.max(1, Math.round(reached * ARROW_STEPS))
        const span = angleBetween(path(0), path(1))
        return [{
            path: Array.from({length: steps + 1}, (_, i) => {
                const t = reached * i / steps
                const ground = path(t)
                const lift = 1 + ARROW_LIFT * span * Math.sin(Math.PI * t)
                return onScreen({x: ground.x * lift, y: ground.y * lift, z: ground.z * lift}, shot, aspect)
            }),
            opacity,
        }]
    })
}

// How far along its way a push is at a time of the replay, from 0 before its first key to 1 at its last.
function reachedOf({keys}: Thrust, replayAt: number): number {
    if (replayAt < keys[0].at) return 0
    for (let i = 1; i < keys.length; i++) {
        if (replayAt < keys[i].at) return (i - 1 + (replayAt - keys[i - 1].at) / Math.max(1, keys[i].at - keys[i - 1].at)) / (keys.length - 1)
    }
    return 1
}

// A push's way on the ground, from 0 to 1 through its keys; a way shorter than shortest starts further back.
function groundOf({keys}: Thrust, shortest: number): (t: number) => Point {
    const points = keys.map(({point}) => point)
    const span = angleBetween(points[0], points.at(-1)!)
    if (span > 1e-4 && span < shortest) points[0] = blend(points.at(-1)!, points[0], shortest / span)
    return (t) => {
        const position = t * (points.length - 1)
        const i = Math.min(points.length - 2, Math.floor(position))
        return blend(points[i], points[i + 1], position - i)
    }
}

// Where a point of the scene is on the screen, from 0 to 1 across and down, for the clip's camera: orthographic, looking
// at the globe's centre from the shot's direction, the world's up its up.
export function onScreen(point: Point, {direction, zoom}: Shot, aspect: number): {x: number, y: number} {
    const back = meanOf([direction]) ?? direction
    const right = normalized(cross({x: 0, y: 1, z: 0}, back))
    const up = cross(back, right)
    return {x: 0.5 + dot(point, right) * zoom / aspect / 2, y: 0.5 - dot(point, up) * zoom / 2}
}

function cross(a: Point, b: Point): Point {
    return {x: a.y * b.z - a.z * b.y, y: a.z * b.x - a.x * b.z, z: a.x * b.y - a.y * b.x}
}

function normalized(point: Point): Point {
    const length = Math.hypot(point.x, point.y, point.z) || 1
    return {x: point.x / length, y: point.y / length, z: point.z / length}
}
