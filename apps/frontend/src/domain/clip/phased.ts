import {between, blend, clamp, framingOf, Shot, smooth} from "./camera.ts"
import {angleBetween, dot, meanOf, Point} from "./geometry.ts"
import {Lane, Phase} from "./phases.ts"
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
const SHORTEST_ARROW = 0.22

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
        const {direction, zoom} = framingOf([...points(phase), ...phase.thrusts.flatMap(({lanes}) => lanes.flatMap(({from, to}) => [from, to]))], aspect)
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
export type DrawnArrow = {path: {x: number, y: number}[], leader: string, opacity: number}

// The arrows of the phase being said: each push's lanes side by side, all growing together along one fixed way as its
// takes are made; they hold on the breath and fade before the next phase.
export function arrowsAt(
    phases: readonly Phase[], spoken: readonly Spoken[], seconds: number, replayAt: number, shot: Shot, aspect: number,
): DrawnArrow[] {
    const k = spoken.findIndex(({from, to}) => seconds >= from - FLIGHT_SECONDS / 2 && seconds < to + ARROW_FADES_SECONDS)
    if (k === -1) return []
    const {phase, from, to} = spoken[k]
    const opacity = clamp((to + ARROW_FADES_SECONDS - seconds) / ARROW_FADES_SECONDS) * clamp((seconds - from + FLIGHT_SECONDS / 2) / 0.2)
    if (opacity <= 0) return []
    const {leader, thrusts} = phases[phase]
    const shortest = SHORTEST_ARROW * 2 * aspect / shot.zoom
    return thrusts.flatMap(({lanes, reach}) => {
        const grown = smooth(reachedOf(reach, replayAt))
        if (grown <= 0) return []
        return lanes.map((lane) => ({path: lanePath(lane, grown, shortest, shot, aspect), leader, opacity}))
    })
}

// How much of a push's takes the replay has played, from 0 to 1, between the times each tenth of them was made.
function reachedOf(reach: readonly number[], replayAt: number): number {
    if (replayAt < reach[0]) return 0
    for (let i = 1; i < reach.length; i++) {
        if (replayAt < reach[i]) return (i - 1 + (replayAt - reach[i - 1]) / Math.max(1, reach[i] - reach[i - 1])) / (reach.length - 1)
    }
    return 1
}

// A lane on the screen, as far as it has grown: along the great circle from its tail to its tip, arcing off the globe.
function lanePath({from, to}: Lane, grown: number, shortest: number, shot: Shot, aspect: number): {x: number, y: number}[] {
    const away = angleBetween(from, to)
    const tail = away < shortest ? blend(to, from, shortest / away) : from
    const span = Math.max(away, shortest)
    const steps = Math.max(1, Math.round(grown * ARROW_STEPS))
    return Array.from({length: steps + 1}, (_, i) => {
        const t = grown * i / steps
        const ground = blend(tail, to, t)
        const lift = 1 + ARROW_LIFT * span * Math.sin(Math.PI * t)
        return onScreen({x: ground.x * lift, y: ground.y * lift, z: ground.z * lift}, shot, aspect)
    })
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
