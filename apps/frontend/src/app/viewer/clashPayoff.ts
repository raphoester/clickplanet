import * as THREE from "three"
import {reached, type WavePlan, wavePlan} from "@clickplanet/globe/domain/fortifyWave.ts"
import type {ScreenBox} from "./stakeArrows.ts"
import "./clashPayoff.css"

// The "+40" rises this long: its animation's length in clashPayoff.css.
export const POP_MS = 1_600
// The pop rises this far over its tile, in CSS pixels: its 56 px words end 1.7 times their height up
// (clashPayoff.css). Its tile sits at least this far under the room's top, so the words never go under the top bar:
// at 90 a rise to 3.2 times took them off a sideways phone's screen.
const POP_RISE = 100
// And at least this far from the room's other edges.
const POP_MARGIN = 40

// A stake tile that turns: the flag it turns from, and the account whose bet it was.
export type PayoffTile = {tile: number, from: string, account: string}

// A clash's end on the globe: the tiles the winners took, each painted in its loser's flag until a wave reaches it.
// delta: the player's own tiles won, less those lost.
export type Payoff = {winner: string, tiles: readonly PayoffTile[], delta: number, me: string | undefined}

// One stop of the payoff: the camera frames its tiles, they turn from `centre`, and `delta` rises there when not 0.
export type PayoffLeg = {tiles: number[], centre: number, delta: number}

// The stops of a payoff, each no wider than `spread` from its middle, so one camera shows its tiles. Bets near each other
// turn in one look, far ones each in turn, and a bet wider than one look is cut. A loser's own bet comes first and its
// loss rises from it; a winner's gain rises on the first stop. A loss whose tiles do not turn rises nowhere, and when
// nothing turns there is no stop at all.
export function payoffLegs(payoff: Payoff, positions: ArrayLike<number>, spread: number): PayoffLeg[] {
    const bets = new Map<string, number[]>()
    for (const {tile, account} of payoff.tiles) bets.set(account, [...bets.get(account) ?? [], tile])
    const own = new Set(payoff.me === undefined ? [] : bets.get(payoff.me) ?? [])
    const tiles = [...bets.entries()]
        .sort(([a, x], [b, y]) => Number(b === payoff.me) - Number(a === payoff.me) || y.length - x.length)
        .flatMap(([, bet]) => bet)
    const legs: number[][] = []
    for (const tile of tiles) {
        const near = legs.find((leg) => spreadOf([...leg, tile], positions) <= spread)
        if (near) near.push(tile)
        else legs.push([tile])
    }
    const pops = payoff.delta > 0 || (payoff.delta < 0 && own.size > 0)
    return legs.map((leg, k) => {
        const mine = leg.filter((tile) => own.has(tile))
        const from = k === 0 && mine.length > 0 ? mine : leg
        return {tiles: leg, centre: nearestTo(meanOf(from, positions), from, positions), delta: k === 0 && pops ? payoff.delta : 0}
    })
}

type Vector = {x: number, y: number, z: number}

function pointAt(positions: ArrayLike<number>, tile: number): Vector {
    const at = (tile - 1) * 3
    const x = positions[at], y = positions[at + 1], z = positions[at + 2]
    const length = Math.hypot(x, y, z) || 1
    return {x: x / length, y: y / length, z: z / length}
}

function meanOf(tiles: readonly number[], positions: ArrayLike<number>): Vector {
    const sum = {x: 0, y: 0, z: 0}
    for (const tile of tiles) {
        const point = pointAt(positions, tile)
        sum.x += point.x
        sum.y += point.y
        sum.z += point.z
    }
    const length = Math.hypot(sum.x, sum.y, sum.z) || 1
    return {x: sum.x / length, y: sum.y / length, z: sum.z / length}
}

const cosOf = (a: Vector, b: Vector) => a.x * b.x + a.y * b.y + a.z * b.z

function spreadOf(tiles: readonly number[], positions: ArrayLike<number>): number {
    const mean = meanOf(tiles, positions)
    let least = 1
    for (const tile of tiles) least = Math.min(least, cosOf(mean, pointAt(positions, tile)))
    return Math.acos(Math.max(-1, least))
}

function nearestTo(mean: Vector, tiles: readonly number[], positions: ArrayLike<number>): number {
    let best = tiles[0], most = -2
    for (const tile of tiles) {
        const along = cosOf(mean, pointAt(positions, tile))
        if (along > most) {
            most = along
            best = tile
        }
    }
    return best
}

export type PayoffWave = {
    // A wave that starts at `seconds`, after the flight to its stop: its plan is the tiles still to turn.
    start(tiles: readonly number[], centre: number, seconds: number, delta: number): void
    // True while a wave runs or waits, so its frames are drawn.
    update(seconds: number, camera: THREE.Camera): boolean
    // Turns at once every tile a wave still holds back.
    finish(): void
    dispose(): void
}

type Running = {plan: WavePlan, startsAt: number, shown: number, centre: THREE.Vector3, delta: number, popped: boolean}

type Pop = {element: HTMLElement, position: THREE.Vector3}

// Where a pop stands, in the container's pixels: over its tile, kept inside the room the page leaves the globe.
export function popPlace(ndc: {x: number, y: number}, size: {width: number, height: number}, room: ScreenBox): {x: number, y: number} {
    const x = (ndc.x * 0.5 + 0.5) * size.width
    const y = (-ndc.y * 0.5 + 0.5) * size.height
    const within = (value: number, least: number, most: number) => least > most ? (least + most) / 2 : Math.min(Math.max(value, least), most)
    return {
        x: within(x, room.left + POP_MARGIN, room.right - POP_MARGIN),
        y: within(y, room.top + POP_RISE, room.bottom - POP_MARGIN),
    }
}

// As a fortification's wave shows its shields (fortifyWaves.ts): the tiles in the order the front reaches them, each
// turned through `reveal`; the "+40" rises from the centre as the front leaves it, as a rally's "2×" from its tile
// (rallyPops.ts). Unlike a rally's, the pop follows its tile each frame while the camera moves, and stays in the room
// (room: the part of the screen no panel or bar covers). Each stop of a payoff is a wave of its own, waiting for its
// flight.
export function createPayoffWave(container: HTMLElement, positions: Float32Array, reveal: (tiles: readonly number[]) => void, text: (delta: number) => string, room: () => ScreenBox): PayoffWave {
    let running: Running[] = []
    let pops: Pop[] = []
    const projected = new THREE.Vector3()

    const place = (pop: Pop, camera: THREE.Camera) => {
        projected.copy(pop.position).project(camera)
        const {x, y} = popPlace(projected, {width: container.clientWidth, height: container.clientHeight}, room())
        pop.element.style.left = `${x.toFixed(1)}px`
        pop.element.style.top = `${y.toFixed(1)}px`
    }

    const remove = (pop: Pop) => {
        pop.element.remove()
        pops = pops.filter((other) => other !== pop)
    }

    const rise = (position: THREE.Vector3, camera: THREE.Camera, delta: number) => {
        const element = document.createElement("span")
        element.className = `clash-payoff-pop ${delta > 0 ? "clash-payoff-pop--gain" : "clash-payoff-pop--loss"}`
        element.setAttribute("aria-hidden", "true")
        element.textContent = text(delta)
        const pop = {element, position: position.clone()}
        element.addEventListener("animationend", () => remove(pop), {once: true})
        setTimeout(() => remove(pop), POP_MS)
        pops.push(pop)
        place(pop, camera)
        container.append(element)
    }

    const show = (wave: Running, upTo: number) => {
        if (upTo <= wave.shown) return
        reveal(Array.from(wave.plan.tiles.subarray(wave.shown, upTo)))
        wave.shown = upTo
    }

    return {
        start(tiles, centre, seconds, delta) {
            const at = (centre - 1) * 3
            running.push({
                plan: wavePlan(tiles, positions, centre),
                startsAt: seconds,
                shown: 0,
                centre: new THREE.Vector3(positions[at], positions[at + 1], positions[at + 2]),
                delta,
                popped: false,
            })
        },

        update(seconds, camera) {
            for (const pop of pops) place(pop, camera)
            if (running.length === 0) return pops.length > 0
            for (const wave of running) {
                const elapsed = seconds - wave.startsAt
                if (elapsed < 0) continue
                if (!wave.popped) {
                    wave.popped = true
                    if (wave.delta !== 0) rise(wave.centre, camera, wave.delta)
                }
                show(wave, reached(wave.plan, elapsed))
            }
            running = running.filter((wave) => wave.shown < wave.plan.tiles.length)
            return true
        },

        finish() {
            for (const wave of running) show(wave, wave.plan.tiles.length)
            running = []
        },

        dispose() {
            running = []
            for (const pop of [...pops]) remove(pop)
        },
    }
}
