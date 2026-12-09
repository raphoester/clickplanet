import type {Glints} from "./clickGlints.ts"
import {RESTING_ZOOM} from "./zoom.ts"

// When the loop draws a frame, keeps ticking or sleeps: the rule both games' globes run on a FrameLoop.

const IDLE_FRAME_MS = 16

// A pulse that only says "look here", and a glint on a page nobody touches, are drawn at 20 frames a second.
const AMBIENT_FRAME_MS = 50

export const SPIN_TURNS_PER_MINUTE = 2

const MAX_SPIN_STEP_MS = 100

export function spinStep(sinceLastTick: number): number {
    return Math.min(Math.max(sinceLastTick, 0), MAX_SPIN_STEP_MS) / 1000
}

const WATCHED_FOR_MS = 60_000

export const INPUTS = ['pointerdown', 'pointermove', 'wheel', 'keydown', 'touchstart'] as const

// On <html> while nobody watches: index.css pauses the endless animations under it.
export const UNWATCHED_ATTRIBUTE = 'data-unwatched'

export type Attention = {
    lastInputAt: number
    now: number
}

export function watched({lastInputAt, now}: Attention): boolean {
    return now - lastInputAt < WATCHED_FOR_MS
}

export type Spin = Attention & {
    zoom: number
}

export function spins({zoom, ...attention}: Spin): boolean {
    return zoom <= RESTING_ZOOM && watched(attention)
}

// The shaders' beat (display/vertex.glsl's PULSE_RATE): faintest at three quarters of each period.
const BEAT_SECONDS = 1.1

// A clock held on a trough is one only to rounding: without the slack it would creep on to the next.
const TROUGH_SLACK = 1e-9

export type Beat = {
    clock: number
    step: number
    attended: boolean
}

export function beatClock({clock, step, attended}: Beat): number {
    if (attended) return clock + step
    return Math.min(clock + step, nextTrough(clock))
}

function nextTrough(clock: number): number {
    return (Math.ceil(clock / BEAT_SECONDS - 0.75 - TROUGH_SLACK) + 0.75) * BEAT_SECONDS
}

export const INTERACTION_GRACE_MS = 1_000

export type Tick = {
    turned: boolean
    changed: boolean
    glints: Glints
    ambient: boolean
    attended: boolean
    at: number
    drawnAt: number
    interactingUntil: number
    sinceLastTick: number
}

export function drawsFrame(
    {turned, changed, glints, ambient, attended, at, drawnAt, interactingUntil, sinceLastTick}: Tick,
): boolean {
    const atOnce = changed || glints === "over"
    const paced = ambient || glints === "playing"
    if (!turned && !atOnce && !paced) return false
    if (atOnce || at <= interactingUntil) return true
    const idlePace = turned || (glints === "playing" && attended)
    return at + sinceLastTick / 2 >= drawnAt + (idlePace ? IDLE_FRAME_MS : AMBIENT_FRAME_MS)
}

export type Wait = Tick & {
    flying: boolean
    directed: boolean
}

// After a tick that drew nothing: whether a frame is still to come at the display's pace, or the loop can sleep.
export function ticksOn({turned, glints, ambient, at, interactingUntil, flying, directed}: Wait): boolean {
    return turned || glints === "playing" || ambient || at <= interactingUntil || flying || directed
}
